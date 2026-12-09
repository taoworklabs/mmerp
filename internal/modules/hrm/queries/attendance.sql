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
