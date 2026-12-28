-- name: PayComponents :many
SELECT c.*, EXISTS (SELECT 1 FROM hrm.payroll_entries e WHERE e.component_id = c.id)::bool AS used
FROM hrm.pay_components c ORDER BY lower(c.name);

-- name: LockPayComponent :one
SELECT * FROM hrm.pay_components WHERE id = $1 FOR UPDATE;

-- name: PayComponentUsed :one
SELECT EXISTS (SELECT 1 FROM hrm.payroll_entries WHERE component_id = $1);

-- name: PayComponentsByID :many
SELECT * FROM hrm.pay_components WHERE id = ANY(@ids::bigint[]);

-- name: CreatePayComponent :one
INSERT INTO hrm.pay_components (name, taxable, basis, active) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: UpdatePayComponent :exec
UPDATE hrm.pay_components SET name = $2, taxable = $3, basis = $4, active = $5 WHERE id = $1;

-- name: PayrollEntries :many
SELECT x.employee_id, x.component_id, x.data, e.code, e.full_name, c.name AS component_name, c.taxable
FROM hrm.payroll_entries x
JOIN hrm.employees e ON e.id = x.employee_id
JOIN hrm.pay_components c ON c.id = x.component_id
WHERE x.payroll_id = $1 ORDER BY x.id;

-- name: DeletePayrollEntries :exec
DELETE FROM hrm.payroll_entries WHERE payroll_id = $1;

-- name: InsertPayrollEntry :exec
INSERT INTO hrm.payroll_entries (payroll_id, employee_id, component_id, data) VALUES ($1, $2, $3, $4);
