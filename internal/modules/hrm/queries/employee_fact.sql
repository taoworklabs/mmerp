-- name: EmployeeFacts :many
-- What was stated of an employee, the statement that holds first: the latest to start, then the
-- latest made.
SELECT f.id, f.key, f.data, f.from_date, f.created_at, u.name AS created_by
FROM hrm.employee_facts f JOIN iam.users u ON u.id = f.created_by
WHERE f.employee_id = $1 ORDER BY f.key, f.from_date DESC, f.id DESC;

-- name: PersonFacts :many
-- What was stated of the person an employee is, whichever profile it was written on, the statement
-- that holds first.
WITH RECURSIVE up (id, previous_id) AS (
    SELECT e.id, e.previous_id FROM hrm.employees e WHERE e.id = @employee_id
    UNION ALL
    SELECT e.id, e.previous_id FROM up u JOIN hrm.employees e ON e.id = u.previous_id
), own (id) AS (
    SELECT up.id FROM up
    UNION
    SELECT n.id FROM own o JOIN hrm.employees n ON n.previous_id = o.id
)
SELECT f.id, f.employee_id, f.key, f.data, f.from_date, f.created_at, u.name AS created_by
FROM hrm.employee_facts f JOIN iam.users u ON u.id = f.created_by
WHERE f.employee_id IN (SELECT own.id FROM own) AND f.key = ANY(@keys::text[]) ORDER BY f.key, f.from_date DESC, f.id DESC;

-- name: PersonLegalEntities :many
-- The legal entities a person has been employed by, and under which profile.
WITH RECURSIVE up (id, previous_id) AS (
    SELECT e.id, e.previous_id FROM hrm.employees e WHERE e.id = @employee_id
    UNION ALL
    SELECT e.id, e.previous_id FROM up u JOIN hrm.employees e ON e.id = u.previous_id
), own (id) AS (
    SELECT up.id FROM up
    UNION
    SELECT n.id FROM own o JOIN hrm.employees n ON n.previous_id = o.id
)
SELECT DISTINCT own.id AS profile, o.id, o.name FROM own JOIN hrm.contracts c ON c.employee_id = own.id JOIN record.documents d ON d.id = c.id
  JOIN iam.org_units o ON o.id = d.legal_entity_id
WHERE d.status = 'posted' ORDER BY own.id, o.id;

-- name: SaveEmployeeFact :one
INSERT INTO hrm.employee_facts (employee_id, key, data, from_date, created_by)
VALUES (@employee_id, @key, @data, @from_date, @created_by) RETURNING id;

-- name: LastClosedDay :one
-- The last day of the legal entity's closed payrolls, or of the employee's leaving payment; null
-- without one.
SELECT max(period_end)::date FROM (
    SELECT p.period_end FROM hrm.payroll_periods p WHERE p.legal_entity_id = @legal_entity_id AND p.posted_payroll_id IS NOT NULL
    UNION ALL
    SELECT s.period_end FROM hrm.payroll_settlements s WHERE s.employee_id = @employee_id
) closed;
