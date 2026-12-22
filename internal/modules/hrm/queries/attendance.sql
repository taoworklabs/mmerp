-- name: ShiftTypes :many
SELECT * FROM hrm.shift_types ORDER BY lower(name);

-- name: CreateShiftType :one
INSERT INTO hrm.shift_types (name, start_time, end_time, break_start, break_minutes, late_grace_minutes, early_grace_minutes, active)
VALUES (@name, CAST(@start_time::text AS time), CAST(@end_time::text AS time), CAST(sqlc.narg(break_start)::text AS time),
        @break_minutes, @late_grace_minutes, @early_grace_minutes, @active)
RETURNING id;

-- name: UpdateShiftType :execrows
UPDATE hrm.shift_types SET name = @name, start_time = CAST(@start_time::text AS time), end_time = CAST(@end_time::text AS time),
    break_start = CAST(sqlc.narg(break_start)::text AS time), break_minutes = @break_minutes,
    late_grace_minutes = @late_grace_minutes, early_grace_minutes = @early_grace_minutes, active = @active
WHERE id = @id;

-- name: ShiftTypeActive :one
SELECT active FROM hrm.shift_types WHERE id = $1;

-- name: SetEmployeeShift :exec
UPDATE hrm.employees SET shift_type_id = sqlc.narg(shift_type_id), version = version + 1 WHERE id = @id;

-- name: UpsertShiftDay :exec
INSERT INTO hrm.shift_days (employee_id, date, shift_type_id) VALUES (@employee_id, @date, sqlc.narg(shift_type_id))
ON CONFLICT (employee_id, date) DO UPDATE SET shift_type_id = EXCLUDED.shift_type_id;

-- name: DeleteShiftDay :exec
DELETE FROM hrm.shift_days WHERE employee_id = @employee_id AND date = @date;

-- name: PunchNetworks :many
SELECT network::text FROM hrm.punch_networks WHERE legal_entity_id = $1 ORDER BY network;

-- name: DeletePunchNetworks :exec
DELETE FROM hrm.punch_networks WHERE legal_entity_id = $1;

-- name: InsertPunchNetworks :exec
INSERT INTO hrm.punch_networks (legal_entity_id, network)
SELECT sqlc.arg(entity)::bigint, n::cidr FROM unnest(sqlc.arg(networks)::text[]) AS n ON CONFLICT DO NOTHING;

-- name: PunchAllowed :one
-- Allowed when the legal entity lists no networks, or one holds the address.
SELECT (NOT EXISTS (SELECT 1 FROM hrm.punch_networks WHERE legal_entity_id = sqlc.arg(entity)::bigint)
    OR EXISTS (SELECT 1 FROM hrm.punch_networks WHERE legal_entity_id = sqlc.arg(entity)::bigint AND network >>= CAST(sqlc.arg(ip)::text AS inet)))::boolean AS allowed;

-- name: InsertPunch :one
INSERT INTO hrm.punches (employee_id, at, source, ip, user_agent, created_by)
VALUES (@employee_id, @at, @source, CAST(sqlc.narg(ip)::text AS inet), sqlc.narg(user_agent), @created_by)
RETURNING id;

-- name: GetPunch :one
SELECT employee_id, at, source FROM hrm.punches WHERE id = $1;

-- name: DeletePunch :exec
DELETE FROM hrm.punches WHERE id = $1;

-- name: PunchesBetween :many
-- Punches of the employees from (inclusive) to (exclusive), in time order.
SELECT id, employee_id, at, source, ip, user_agent
FROM hrm.punches
WHERE employee_id = ANY(@employee_ids::bigint[]) AND at >= @from_at AND at < @to_at
ORDER BY employee_id, at;

-- name: ShiftOverrides :many
SELECT employee_id, date, shift_type_id FROM hrm.shift_days
WHERE employee_id = ANY(@employee_ids::bigint[]) AND date BETWEEN @from_date AND @to_date;

-- name: EmployeeShifts :many
SELECT id, shift_type_id FROM hrm.employees WHERE id = ANY(@employee_ids::bigint[]);

-- name: AttendanceEmployees :many
-- Employees of the unit at the end of the period who are employed during it.
SELECT e.id, e.code, e.full_name, e.hire_date, e.termination_date
FROM hrm.employees e
JOIN LATERAL (
    SELECT h.org_unit_id FROM hrm.work_history h
    WHERE h.employee_id = e.id AND (h.from_date IS NULL OR h.from_date <= @period_end::date)
    ORDER BY h.from_date DESC NULLS LAST LIMIT 1
) w ON true
WHERE w.org_unit_id = @org_unit_id::bigint AND e.hire_date <= @period_end::date
  AND (e.termination_date IS NULL OR e.termination_date >= @period_start::date)
ORDER BY lower(e.code);

-- name: EmployeesByAttendanceCodes :many
-- Who has each code, then the profiles before theirs, newest first.
WITH RECURSIVE holder (code, id, org_unit_id, hire_date, previous_id, depth) AS (
    SELECT e.attendance_code, e.id, e.org_unit_id, e.hire_date, e.previous_id, 0
    FROM hrm.employees e WHERE e.attendance_code = ANY(@codes::text[])
    UNION ALL
    SELECT h.code, p.id, p.org_unit_id, p.hire_date, p.previous_id, h.depth + 1
    FROM holder h JOIN hrm.employees p ON p.id = h.previous_id
)
SELECT h.code::text AS code, h.id, h.org_unit_id, h.hire_date FROM holder h ORDER BY h.code, h.depth;

-- name: ImportPunches :execrows
-- A punch already there is skipped, so a file can be imported again.
INSERT INTO hrm.punches (employee_id, at, source, created_by)
SELECT unnest(@employee_ids::bigint[]), unnest(@ats::timestamptz[]), 'import', @created_by
ON CONFLICT (employee_id, at) DO NOTHING;

-- name: SetEmployeeAttendance :exec
UPDATE hrm.employees SET shift_type_id = sqlc.narg(shift_type_id), attendance_code = sqlc.narg(attendance_code), version = version + 1 WHERE id = @id;
