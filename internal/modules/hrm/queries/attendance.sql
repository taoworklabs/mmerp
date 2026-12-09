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
