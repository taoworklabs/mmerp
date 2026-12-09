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
UPDATE hrm.employees SET shift_type_id = sqlc.narg(shift_type_id) WHERE id = @id;

-- name: UpsertShiftDay :exec
INSERT INTO hrm.shift_days (employee_id, date, shift_type_id) VALUES (@employee_id, @date, sqlc.narg(shift_type_id))
ON CONFLICT (employee_id, date) DO UPDATE SET shift_type_id = EXCLUDED.shift_type_id;

-- name: DeleteShiftDay :exec
DELETE FROM hrm.shift_days WHERE employee_id = @employee_id AND date = @date;
