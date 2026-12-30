-- name: OwnProfiles :many
-- The user's profile, or one for each job, and the ones before that their account has held, newest first. The
-- account is checked at each, so linking one to a profile does not open another person's past.
WITH RECURSIVE own (id, previous_id, depth) AS (
    SELECT e.id, e.previous_id, 0 FROM hrm.employees e WHERE e.user_id = @user_id::bigint
    UNION ALL
    SELECT p.id, p.previous_id, own.depth + 1 FROM own JOIN hrm.employees p ON p.id = own.previous_id
    WHERE p.former_user_id = @user_id::bigint
)
SELECT own.id FROM own ORDER BY own.depth, own.id DESC;

-- name: MyPostedPayrollLines :many
-- The profiles' lines on posted payrolls, newest period first, the last paid of each first.
SELECT p.id, l.employee_id, u.name AS employer, p.kind, p.period_start, p.pay_date, l.data
FROM hrm.payroll_lines l JOIN hrm.payrolls p ON p.id = l.payroll_id JOIN record.documents d ON d.id = p.id
JOIN iam.org_units u ON u.id = d.legal_entity_id
WHERE l.employee_id = ANY(@ids::bigint[]) AND d.status = 'posted'
ORDER BY p.period_start DESC, p.pay_date DESC, p.id DESC, l.employee_id DESC;

-- name: MyPayrollLine :one
-- The newest of the profiles on the payroll.
SELECT p.id, l.employee_id, u.name AS employer, d.number, p.kind, p.period_start, p.pay_date, l.data, p.policy
FROM hrm.payroll_lines l JOIN hrm.payrolls p ON p.id = l.payroll_id JOIN record.documents d ON d.id = p.id
JOIN iam.org_units u ON u.id = d.legal_entity_id
WHERE l.employee_id = ANY(@ids::bigint[]) AND p.id = @payroll_id AND d.status = 'posted'
ORDER BY l.employee_id DESC LIMIT 1;

-- name: MyTimesheetLines :many
-- The employee's worked days on the month's timesheets that are not cancelled.
SELECT l.date, l.days::text AS days, d.status
FROM hrm.timesheet_lines l JOIN hrm.timesheets t ON t.id = l.timesheet_id JOIN record.documents d ON d.id = t.id
WHERE l.employee_id = @employee_id AND t.period_start = @period_start AND d.status <> 'cancelled'
  AND (t.employee_id IS NOT NULL OR NOT EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = l.employee_id AND o.period_start = t.period_start))
ORDER BY l.date;

-- name: MyLeaves :many
SELECT r.start_date, r.end_date, r.days::text AS days, t.name AS type_name, t.paid, r.start_half
FROM hrm.leave_requests r JOIN hrm.leave_types t ON t.id = r.leave_type_id JOIN record.documents d ON d.id = r.id
WHERE r.employee_id = @employee_id AND d.status = 'posted' AND r.start_date <= @to_date::date AND r.end_date >= @from_date::date
ORDER BY r.start_date, r.id;

-- name: MyOvertime :many
SELECT o.date, (o.day_hours + o.night_hours)::text AS hours
FROM hrm.overtime_requests o JOIN record.documents d ON d.id = o.id
WHERE o.employee_id = @employee_id AND d.status = 'posted' AND o.date BETWEEN @from_date::date AND @to_date::date
ORDER BY o.date, o.id;
