-- name: ReportEmployees :many
SELECT e.id, e.code, e.full_name, e.date_of_birth, e.org_unit_id, e.hire_date, e.termination_date, e.national_id,
       e.social_insurance_no, e.tax_code
FROM hrm.employees e WHERE e.id = ANY(@ids::bigint[]);

-- name: ReportContracts :many
-- Posted contracts and addenda of the employees with the legal entity; an addendum runs to its
-- original's end.
SELECT c.employee_id, c.parent_id, c.start_date, coalesce(p.end_date, c.end_date) AS end_date, t.fixed_term
FROM hrm.contracts c JOIN record.documents d ON d.id = c.id LEFT JOIN hrm.contracts p ON p.id = c.parent_id
  JOIN hrm.contract_types t ON t.id = c.contract_type_id
WHERE d.status = 'posted' AND d.legal_entity_id = @legal_entity_id AND c.employee_id = ANY(@ids::bigint[])
ORDER BY c.employee_id, c.start_date, c.id;

-- name: PITAuthorisationCandidates :many
-- Everyone on a posted payroll of the legal entity paid in the year, whether on that of the
-- December period, and which legal entity, if any, they authorised for the year.
SELECT e.id, e.code, e.full_name, EXISTS (
    SELECT 1 FROM hrm.payroll_periods dp JOIN hrm.payroll_lines dl ON dl.payroll_id = dp.posted_payroll_id
    WHERE dp.legal_entity_id = @legal_entity_id AND dp.period_start = make_date(@year::int, 12, 1) AND dl.employee_id = e.id)::bool AS december,
  a.legal_entity_id AS authorised_to
FROM hrm.payroll_periods pp JOIN hrm.payrolls p ON p.id = pp.posted_payroll_id JOIN hrm.payroll_lines l ON l.payroll_id = p.id
  JOIN hrm.employees e ON e.id = l.employee_id
  LEFT JOIN hrm.pit_authorisations a ON a.employee_id = e.id AND a.year = @year::int
WHERE pp.legal_entity_id = @legal_entity_id AND p.pay_date >= make_date(@year::int, 1, 1)
  AND p.pay_date <= make_date(@year::int, 12, 31)
GROUP BY e.id, a.legal_entity_id ORDER BY lower(e.code);

-- name: PayDates :many
-- Every payroll of the legal entity not cancelled, by period, with when it pays; posted is the
-- one that closed its period.
SELECT p.id, p.period_start, p.pay_date, coalesce(pp.posted_payroll_id = p.id, false)::bool AS posted
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
  LEFT JOIN hrm.payroll_periods pp ON pp.legal_entity_id = d.legal_entity_id AND pp.period_start = p.period_start
WHERE d.legal_entity_id = @legal_entity_id AND d.status <> 'cancelled'
ORDER BY p.period_start, p.id;

-- name: PITAuthorisedByOtherProfile :many
-- The employees among @ids who authorised another legal entity for the year on another profile.
WITH RECURSIVE earlier (employee_id, id) AS (
    SELECT e.id, e.previous_id FROM hrm.employees e WHERE e.id = ANY(@ids::bigint[]) AND e.previous_id IS NOT NULL
    UNION ALL
    SELECT x.employee_id, p.previous_id FROM earlier x JOIN hrm.employees p ON p.id = x.id WHERE p.previous_id IS NOT NULL
), later (employee_id, id) AS (
    SELECT n.previous_id, n.id FROM hrm.employees n WHERE n.previous_id = ANY(@ids::bigint[])
    UNION ALL
    SELECT x.employee_id, n.id FROM later x JOIN hrm.employees n ON n.previous_id = x.id
), other (employee_id, id) AS (
    SELECT * FROM earlier UNION ALL SELECT * FROM later
)
SELECT DISTINCT o.employee_id::bigint AS employee_id FROM other o JOIN hrm.pit_authorisations a ON a.employee_id = o.id
WHERE a.year = @year::int AND a.legal_entity_id <> @legal_entity_id::bigint;

-- name: PITAuthorised :many
SELECT employee_id FROM hrm.pit_authorisations WHERE legal_entity_id = $1 AND year = $2;

-- name: DeletePITAuthorisations :exec
DELETE FROM hrm.pit_authorisations WHERE legal_entity_id = $1 AND year = $2;

-- name: InsertPITAuthorisations :exec
INSERT INTO hrm.pit_authorisations (employee_id, year, legal_entity_id)
SELECT unnest(@employee_ids::bigint[]), @year::int, @legal_entity_id;
