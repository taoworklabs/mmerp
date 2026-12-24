-- name: EmployeeFacts :many
-- What was stated of an employee, the statement that holds first: the latest to start, then the
-- latest made.
SELECT f.id, f.key, f.data, f.from_date, f.created_at, u.name AS created_by
FROM hrm.employee_facts f JOIN iam.users u ON u.id = f.created_by
WHERE f.employee_id = $1 ORDER BY f.key, f.from_date DESC, f.id DESC;

-- name: SaveEmployeeFact :one
INSERT INTO hrm.employee_facts (employee_id, key, data, from_date, created_by)
VALUES (@employee_id, @key, @data, @from_date, @created_by) RETURNING id;

-- name: LastClosedDay :one
-- The last day of the legal entity's closed payrolls; null without one.
SELECT max(period_end)::date FROM hrm.payroll_periods WHERE legal_entity_id = $1 AND posted_payroll_id IS NOT NULL;
