-- name: CreateTimesheet :exec
INSERT INTO hrm.timesheets (id, org_unit_id, period_start, period_end, employee_id) VALUES ($1, $2, $3, $4, $5);

-- name: GetTimesheet :one
SELECT t.*, u.name AS org_unit_name, e.code AS employee_code, e.full_name AS employee_name
FROM hrm.timesheets t
JOIN iam.org_units u ON u.id = t.org_unit_id LEFT JOIN hrm.employees e ON e.id = t.employee_id
WHERE t.id = $1;

-- name: UpdateTimesheetPeriod :exec
UPDATE hrm.timesheets SET period_start = $2, period_end = $3 WHERE id = $1;

-- name: DeactivateTimesheet :exec
UPDATE hrm.timesheets SET active = false WHERE id = $1;

-- name: DeleteTimesheet :exec
DELETE FROM hrm.timesheets WHERE id = $1;

-- name: TimesheetEmployees :many
-- The grid: employees of exactly the unit at the end of the period, employed during it, and
-- anyone with lines, but who has a timesheet of their own; on that one, only they.
SELECT e.id, e.code, e.full_name, e.hire_date, e.termination_date
FROM hrm.employees e
JOIN LATERAL (
    SELECT h.org_unit_id FROM hrm.work_history h
    WHERE h.employee_id = e.id AND (h.from_date IS NULL OR h.from_date <= @period_end::date)
    ORDER BY h.from_date DESC NULLS LAST LIMIT 1
) w ON true
WHERE CASE WHEN sqlc.narg(employee_id)::bigint IS NOT NULL THEN e.id = sqlc.narg(employee_id) ELSE
  (w.org_unit_id = @org_unit_id::bigint AND e.hire_date <= @period_end::date
       AND (e.termination_date IS NULL OR e.termination_date >= @period_start::date)
   OR e.id IN (SELECT l.employee_id FROM hrm.timesheet_lines l WHERE l.timesheet_id = @timesheet_id))
  AND NOT EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = e.id AND o.period_start = @period_start) END
ORDER BY lower(e.code);

-- name: TimesheetLines :many
-- What a unit's timesheet still says of someone who has one of their own does not count.
SELECT l.employee_id, l.date, l.days::text AS days FROM hrm.timesheet_lines l JOIN hrm.timesheets t ON t.id = l.timesheet_id
WHERE t.id = $1 AND (t.employee_id IS NOT NULL
  OR NOT EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = l.employee_id AND o.period_start = t.period_start))
ORDER BY l.employee_id, l.date;

-- name: DeleteTimesheetLines :exec
DELETE FROM hrm.timesheet_lines WHERE timesheet_id = $1;

-- name: InsertTimesheetLines :exec
INSERT INTO hrm.timesheet_lines (timesheet_id, employee_id, date, days)
SELECT @timesheet_id::bigint, unnest(@employee_ids::bigint[]), unnest(@dates::date[]), unnest(@days::text[])::numeric;

-- name: TimesheetListBase :many
-- data:base
SELECT t.id, d.number, d.status, t.org_unit_id, u.name AS org_unit_name, t.period_start, t.period_end, t.employee_id, e.code AS employee_code, e.full_name AS employee_name
FROM hrm.timesheets t
JOIN record.documents d ON d.id = t.id
JOIN iam.org_units u ON u.id = t.org_unit_id
LEFT JOIN hrm.employees e ON e.id = t.employee_id;

-- name: DeleteTimesheetLinesOf :exec
DELETE FROM hrm.timesheet_lines WHERE timesheet_id = @timesheet_id AND employee_id = ANY(@employee_ids::bigint[]);

-- name: LinesElsewhere :many
-- Days the employees have on the period's other timesheets that are not cancelled.
SELECT l.employee_id, l.date FROM hrm.timesheet_lines l
JOIN hrm.timesheets t ON t.id = l.timesheet_id
WHERE t.active AND t.period_start = @period_start AND t.id <> @timesheet_id AND l.employee_id = ANY(@employee_ids::bigint[]);

-- name: PostedTimesheetOver :one
-- Whether a unit's timesheet for a period is posted, and no other still open has days of an employee.
SELECT (EXISTS (SELECT 1 FROM hrm.timesheets t JOIN record.documents d ON d.id = t.id
                WHERE t.org_unit_id = @org_unit_id AND t.period_start = @period_start AND t.employee_id IS NULL AND d.status = 'posted')
    AND NOT EXISTS (SELECT 1 FROM hrm.timesheet_lines l JOIN hrm.timesheets t ON t.id = l.timesheet_id JOIN record.documents d ON d.id = t.id
                    WHERE l.employee_id = @employee_id AND t.period_start = @period_start AND t.active AND d.status <> 'posted'))::bool;

-- name: MarkOwnTimesheet :exec
INSERT INTO hrm.own_timesheets (employee_id, period_start) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: HasOwnTimesheets :one
SELECT EXISTS (SELECT 1 FROM hrm.own_timesheets WHERE employee_id = $1 AND period_start = $2);

-- name: ApartFromUnit :many
-- Who of a unit at the end of a period is on timesheets of their own for it, with the one that stands.
SELECT e.id AS employee_id, e.code, e.full_name, t.id, d.number, d.status FROM hrm.own_timesheets o JOIN hrm.employees e ON e.id = o.employee_id
  LEFT JOIN hrm.timesheets t ON t.employee_id = o.employee_id AND t.period_start = o.period_start AND t.active LEFT JOIN record.documents d ON d.id = t.id
WHERE o.period_start = @period_start AND @org_unit_id::bigint = (
    SELECT h.org_unit_id FROM hrm.work_history h WHERE h.employee_id = e.id AND (h.from_date IS NULL OR h.from_date <= @period_end::date)
    ORDER BY h.from_date DESC NULLS LAST LIMIT 1)
ORDER BY lower(e.code);

-- name: OpenTimesheetsWith :many
-- Units whose timesheet of the period is not posted and has days of an employee without one of their own.
SELECT DISTINCT t.org_unit_id FROM hrm.timesheet_lines l JOIN hrm.timesheets t ON t.id = l.timesheet_id JOIN record.documents d ON d.id = t.id
WHERE l.employee_id = @employee_id AND t.period_start = @period_start AND t.active AND t.employee_id IS NULL AND d.status <> 'posted'
  AND NOT EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = l.employee_id AND o.period_start = t.period_start);

-- name: OwnTimesheetOf :many
-- The timesheet an employee has of their own for the month of a day.
SELECT d.number FROM hrm.timesheets t JOIN record.documents d ON d.id = t.id
WHERE t.employee_id = @employee_id AND t.active AND @on_date::date BETWEEN t.period_start AND t.period_end;

-- name: CopyTimesheetLines :exec
-- What a new timesheet of one person starts with: the days of the last they had of their own, and after
-- those what other timesheets of the period have of them, since it may have stopped at a last day that
-- has moved.
WITH last AS (
    SELECT t.id FROM hrm.timesheets t WHERE t.employee_id = @employee_id AND t.period_start = @period_start AND t.id <> @timesheet_id
    ORDER BY t.id DESC LIMIT 1
)
INSERT INTO hrm.timesheet_lines (timesheet_id, employee_id, date, days)
SELECT @timesheet_id::bigint, l.employee_id, l.date, max(l.days) FROM hrm.timesheet_lines l JOIN hrm.timesheets t ON t.id = l.timesheet_id
WHERE l.employee_id = @employee_id AND t.period_start = @period_start AND (sqlc.narg(last_day)::date IS NULL OR l.date <= sqlc.narg(last_day))
  AND (t.id = (SELECT id FROM last) OR t.active AND t.employee_id IS NULL
       AND l.date > coalesce((SELECT max(x.date) FROM hrm.timesheet_lines x WHERE x.timesheet_id = (SELECT id FROM last)), '-infinity'))
GROUP BY l.employee_id, l.date;

-- name: OwnTimesheets :many
-- Who is on timesheets of their own for a period, and whether one is posted.
SELECT o.employee_id, EXISTS (SELECT 1 FROM hrm.timesheets t JOIN record.documents d ON d.id = t.id
    WHERE t.employee_id = o.employee_id AND t.period_start = o.period_start AND t.active AND d.status = 'posted')::bool AS posted
FROM hrm.own_timesheets o WHERE o.period_start = @period_start AND o.employee_id = ANY(@ids::bigint[]);
