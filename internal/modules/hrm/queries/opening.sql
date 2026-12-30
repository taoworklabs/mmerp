-- name: CreateOpening :exec
INSERT INTO hrm.payroll_openings (id, first_period, nothing_paid) VALUES ($1, $2, $3);

-- name: UpdateOpening :exec
UPDATE hrm.payroll_openings SET first_period = $2, nothing_paid = $3 WHERE id = $1;

-- name: DeleteOpening :exec
DELETE FROM hrm.payroll_openings WHERE id = $1;

-- name: GetOpening :one
SELECT o.id, o.first_period, o.nothing_paid, d.legal_entity_id, u.name AS legal_entity_name, d.number, d.status, d.version
FROM hrm.payroll_openings o JOIN record.documents d ON d.id = o.id JOIN iam.org_units u ON u.id = d.legal_entity_id
WHERE o.id = $1;

-- name: OpeningListBase :many
-- data:base
SELECT o.id, d.number, d.status, d.legal_entity_id, u.name AS legal_entity_name, o.first_period, o.nothing_paid
FROM hrm.payroll_openings o JOIN record.documents d ON d.id = o.id JOIN iam.org_units u ON u.id = d.legal_entity_id;

-- name: OpeningOf :many
-- The opening figures of a legal entity in force: one, or none.
SELECT o.id, o.first_period, o.nothing_paid, d.number, d.version FROM hrm.payroll_openings o JOIN record.documents d ON d.id = o.id
WHERE d.legal_entity_id = $1 AND d.status = 'posted' ORDER BY o.id LIMIT 1;

-- name: OpeningPays :many
SELECT p.employee_id, p.month, p.class, p.data, e.code, e.full_name FROM hrm.payroll_opening_pays p JOIN hrm.employees e ON e.id = p.employee_id
WHERE p.opening_id = $1 ORDER BY p.month, lower(e.code), p.class DESC;

-- name: OpeningPeople :many
SELECT p.employee_id, p.data, e.code, e.full_name FROM hrm.payroll_opening_people p JOIN hrm.employees e ON e.id = p.employee_id
WHERE p.opening_id = $1 ORDER BY lower(e.code);

-- name: OpeningPeopleOf :many
SELECT employee_id, data FROM hrm.payroll_opening_people WHERE opening_id = $1 AND employee_id = ANY(@ids::bigint[]);

-- name: OpeningPaysOf :many
-- What legal entities say they paid employees in a stretch of months before they used mmerp.
SELECT p.opening_id, d.number, d.version, d.legal_entity_id, p.employee_id, p.month, p.class, p.data
FROM hrm.payroll_opening_pays p JOIN record.documents d ON d.id = p.opening_id
WHERE d.status = 'posted' AND p.employee_id = ANY(@ids::bigint[]) AND p.month BETWEEN @from_date::date AND @to_date::date
ORDER BY p.month, p.opening_id, p.employee_id, p.class;

-- name: DeleteOpeningPays :exec
DELETE FROM hrm.payroll_opening_pays WHERE opening_id = $1;

-- name: InsertOpeningPay :exec
INSERT INTO hrm.payroll_opening_pays (opening_id, employee_id, month, class, data) VALUES ($1, $2, $3, $4, $5);

-- name: DeleteOpeningPeople :exec
DELETE FROM hrm.payroll_opening_people WHERE opening_id = $1;

-- name: InsertOpeningPerson :exec
INSERT INTO hrm.payroll_opening_people (opening_id, employee_id, data) VALUES ($1, $2, $3);

-- name: ClosedPayrollSpan :one
-- Whether a legal entity has closed payrolls other than one, and the first period of any.
SELECT EXISTS (SELECT 1 FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
               WHERE d.legal_entity_id = @legal_entity_id AND d.status = 'posted' AND p.id <> @payroll_id)::bool AS any,
  (SELECT min(p.period_start) FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id WHERE d.legal_entity_id = @legal_entity_id AND d.status = 'posted')::date AS first_period;

-- name: OpeningStaff :many
-- Who a legal entity employed under a posted contract at some time in a stretch of days, a last day
-- after today left aside.
SELECT DISTINCT e.id, e.code, e.full_name FROM hrm.employees e JOIN hrm.contracts c ON c.employee_id = e.id AND c.parent_id IS NULL
  JOIN record.documents d ON d.id = c.id AND d.status = 'posted'
WHERE d.legal_entity_id = @legal_entity_id AND e.hire_date <= @to_date::date AND (e.termination_date IS NULL OR e.termination_date >= @from_date::date OR e.termination_date > @today::date)
  AND c.start_date <= @to_date AND (c.end_date IS NULL OR c.end_date >= @from_date)
ORDER BY e.code;

-- name: OpenedInMonth :many
-- The opening figures in force of a legal entity, if they state pay of the month of @pay_date.
SELECT DISTINCT d.id, d.number, p.month FROM hrm.payroll_opening_pays p JOIN record.documents d ON d.id = p.opening_id
WHERE d.legal_entity_id = @legal_entity_id AND d.status = 'posted' AND p.month = date_trunc('month', @pay_date::date)::date;

-- name: OpeningUsedBy :many
-- The closed payrolls computed on top of opening figures.
SELECT d.number FROM hrm.payroll_sources s JOIN record.documents d ON d.id = s.payroll_id
WHERE s.doc_type = 'hrm.payroll_opening' AND s.doc_id = $1 AND d.status = 'posted' ORDER BY d.number;
