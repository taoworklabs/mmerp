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

-- name: PITPeople :many
-- Everyone the legal entity paid in the year, one row a person: the newest of their profiles it
-- paid, all of those (profiles), who they authorised, and what keeps them from authorising it.
-- present_months is 0 for the whole year.
WITH RECURSIVE pays AS (
    SELECT l.employee_id, pp.legal_entity_id, p.pay_date FROM hrm.payroll_periods pp
      JOIN hrm.payrolls p ON p.id = pp.posted_payroll_id JOIN hrm.payroll_lines l ON l.payroll_id = p.id
    WHERE p.pay_date BETWEEN make_date(@year::int, 1, 1) AND make_date(@year::int, 12, 31)
), up (paid, id, previous_id) AS (
    SELECT e.id, e.id, e.previous_id FROM hrm.employees e
    WHERE e.id IN (SELECT y.employee_id FROM pays y WHERE y.legal_entity_id = @legal_entity_id::bigint)
    UNION ALL
    SELECT u.paid, e.id, e.previous_id FROM up u JOIN hrm.employees e ON e.id = u.previous_id
), person AS (
    SELECT u.id AS root, max(u.paid)::bigint AS id, array_agg(u.paid ORDER BY u.paid)::bigint[] AS profiles
    FROM up u WHERE u.previous_id IS NULL GROUP BY u.id
), every (root, id) AS (
    SELECT n.root, n.root FROM person n
    UNION ALL
    SELECT v.root, e.id FROM every v JOIN hrm.employees e ON e.previous_id = v.id
), pay AS (
    SELECT v.root, count(DISTINCT date_trunc('month', y.pay_date)) FILTER (WHERE y.legal_entity_id = @legal_entity_id::bigint) AS months,
      bool_or(y.legal_entity_id <> @legal_entity_id::bigint) AS elsewhere
    FROM every v JOIN pays y ON y.employee_id = v.id GROUP BY v.root
), authorised AS (
    SELECT v.root, bool_or(a.legal_entity_id = @legal_entity_id::bigint) AS here, bool_or(a.legal_entity_id <> @legal_entity_id::bigint) AS elsewhere,
      max(a.present_months) FILTER (WHERE a.legal_entity_id = @legal_entity_id::bigint) AS present_months
    FROM every v JOIN hrm.pit_authorisations a ON a.employee_id = v.id WHERE a.year = @year::int GROUP BY v.root
), contract AS (
    -- Whether contracts that follow one another add up to three months is not settled, so only
    -- who stays under it either way is told apart.
    SELECT v.root, bool_or(e.termination_date IS NULL OR e.termination_date > make_date(@year::int, 12, 31)) AS stays,
      bool_and(c.end_date IS NOT NULL) AND max(c.end_date) + 1 < min(c.start_date) + interval '3 months' AS short
    FROM every v JOIN hrm.employees e ON e.id = v.id JOIN hrm.contracts c ON c.employee_id = v.id AND c.parent_id IS NULL
      JOIN record.documents d ON d.id = c.id AND d.status = 'posted' AND d.legal_entity_id = @legal_entity_id::bigint
    GROUP BY v.root
)
SELECT e.id, e.code, e.full_name, n.profiles, y.months::int AS months_paid,
  EXISTS (SELECT 1 FROM hrm.payroll_periods dp JOIN hrm.payroll_lines dl ON dl.payroll_id = dp.posted_payroll_id
    WHERE dp.legal_entity_id = @legal_entity_id::bigint AND dp.period_start = make_date(@year::int, 12, 1) AND dl.employee_id = ANY(n.profiles))::bool AS december,
  coalesce(a.here, false)::bool AS authorised, coalesce(a.present_months, 0)::int AS present_months, coalesce(a.elsewhere, false)::bool AS elsewhere,
  y.elsewhere::bool AS paid_elsewhere, (NOT coalesce(c.stays, false))::bool AS has_left, coalesce(c.short, false)::bool AS short_contract
FROM person n JOIN hrm.employees e ON e.id = n.id JOIN pay y ON y.root = n.root
  LEFT JOIN authorised a ON a.root = n.root LEFT JOIN contract c ON c.root = n.root
ORDER BY lower(e.code);

-- name: PayDates :many
-- Every payroll of the legal entity not cancelled, by period, with when it pays; posted is the
-- one that closed its period.
SELECT p.id, p.period_start, p.pay_date, coalesce(pp.posted_payroll_id = p.id, false)::bool AS posted
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
  LEFT JOIN hrm.payroll_periods pp ON pp.legal_entity_id = d.legal_entity_id AND pp.period_start = p.period_start
WHERE d.legal_entity_id = @legal_entity_id AND d.status <> 'cancelled'
ORDER BY p.period_start, p.id;

-- name: DeletePITAuthorisations :exec
DELETE FROM hrm.pit_authorisations WHERE legal_entity_id = $1 AND year = $2;

-- name: InsertPITAuthorisations :exec
-- present_months is 0 for who has none.
INSERT INTO hrm.pit_authorisations (employee_id, year, legal_entity_id, present_months)
SELECT unnest(@employee_ids::bigint[]), @year::int, @legal_entity_id, nullif(unnest(@present_months::int[]), 0);
