-- name: ReportEmployees :many
SELECT e.id, e.code, e.full_name, e.date_of_birth, e.org_unit_id, e.hire_date, e.termination_date, e.national_id,
       e.social_insurance_no, e.tax_code
FROM hrm.employees e WHERE e.id = ANY(@ids::bigint[]);

-- name: ReportContracts :many
-- Posted contracts and addenda of the employees with the legal entity; an addendum runs to its
-- original's end.
SELECT c.employee_id, c.parent_id, c.start_date, coalesce(p.end_date, c.end_date) AS end_date, t.fixed_term, t.category
FROM hrm.contracts c JOIN record.documents d ON d.id = c.id LEFT JOIN hrm.contracts p ON p.id = c.parent_id
  JOIN hrm.contract_types t ON t.id = c.contract_type_id
WHERE d.status = 'posted' AND d.legal_entity_id = @legal_entity_id AND c.employee_id = ANY(@ids::bigint[])
ORDER BY c.employee_id, c.start_date, c.id;

-- name: PITFinalisedOn :many
-- The day the legal entity finalises the year on, one row when someone authorised it; null for
-- those recorded before it was asked.
SELECT DISTINCT finalised_on FROM hrm.pit_authorisations WHERE legal_entity_id = $1 AND year = $2 ORDER BY 1;

-- name: PITPeople :many
-- Everyone the legal entity paid in the year, one row a person: the newest of their profiles it
-- paid, all of those (profiles), who they authorised, and what is known on the day it finalises
-- (finalised_on) of whether they may. A contract is long on its own term, from contract_months:
-- those that follow one another are never added up.
WITH RECURSIVE pays AS (
    SELECT l.employee_id, d.legal_entity_id, p.pay_date FROM hrm.payrolls p
      JOIN record.documents d ON d.id = p.id JOIN hrm.payroll_lines l ON l.payroll_id = p.id
    WHERE d.status = 'posted' AND p.pay_date BETWEEN make_date(@year::int, 1, 1) AND make_date(@year::int, 12, 31)
    UNION ALL
    SELECT o.employee_id, d.legal_entity_id, o.month FROM hrm.payroll_opening_pays o JOIN record.documents d ON d.id = o.opening_id
    WHERE d.status = 'posted' AND o.month BETWEEN make_date(@year::int, 1, 1) AND make_date(@year::int, 12, 31)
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
    SELECT DISTINCT ON (v.root) v.root, a.finalised_on, a.other_income, a.arrived_month, a.review_reasons, a.review_note
    FROM every v JOIN hrm.pit_authorisations a ON a.employee_id = v.id
    WHERE a.year = @year::int AND a.legal_entity_id = @legal_entity_id::bigint ORDER BY v.root, a.employee_id DESC
), other AS (
    SELECT DISTINCT v.root FROM every v JOIN hrm.pit_authorisations a ON a.employee_id = v.id
    WHERE a.year = @year::int AND a.legal_entity_id <> @legal_entity_id::bigint
), profile AS (
    -- A last day still to come is told only to who may view terminations at the unit; to anyone
    -- else the person stays.
    SELECT v.root, e.id, e.hire_date <= @finalised_on::date AND (e.termination_date IS NULL OR e.termination_date >= @finalised_on::date
      OR e.termination_date >= @today::date AND NOT coalesce(@all_units::bool OR e.org_unit_id = ANY(@units::bigint[]), false)) AS employed
    FROM every v JOIN hrm.employees e ON e.id = v.id
), contract AS (
    SELECT p.root, d.legal_entity_id = @legal_entity_id::bigint AS here,
      p.employed AND (c.end_date IS NULL OR c.end_date >= @finalised_on::date) AS current,
      c.start_date <= make_date(@year::int, 12, 31) AND (c.end_date IS NULL OR c.end_date >= make_date(@year::int, 1, 1)) AS in_year,
      c.end_date IS NULL OR c.end_date + 1 >= c.start_date + make_interval(months => @contract_months::int) AS long
    FROM profile p JOIN hrm.contracts c ON c.employee_id = p.id AND c.parent_id IS NULL AND c.start_date <= @finalised_on::date
      JOIN record.documents d ON d.id = c.id AND d.status = 'posted'
), fact AS (
    SELECT c.root, bool_or(c.here AND (c.in_year OR c.current)) AS contracted, bool_or(c.here AND c.in_year AND c.long) AS long_in_year,
      bool_or(c.here AND c.current AND c.long) AS long_now, bool_or(c.here AND c.current) AS here_now, bool_or(NOT c.here AND c.current) AS elsewhere_now
    FROM contract c GROUP BY c.root
)
SELECT e.id, e.code, e.full_name, n.profiles, y.months::int AS months_paid,
  EXISTS (SELECT 1 FROM hrm.payroll_periods dp JOIN hrm.payroll_lines dl ON dl.payroll_id = dp.posted_payroll_id
    WHERE dp.legal_entity_id = @legal_entity_id::bigint AND dp.period_start = make_date(@year::int, 12, 1) AND dl.employee_id = ANY(n.profiles)
    UNION ALL SELECT 1 FROM hrm.payroll_settlements s WHERE s.legal_entity_id = @legal_entity_id AND s.period_start = make_date(@year::int, 12, 1) AND s.employee_id = ANY(n.profiles))::bool AS december,
  (a.root IS NOT NULL)::bool AS authorised, (o.root IS NOT NULL)::bool AS elsewhere,
  a.finalised_on, a.other_income, a.arrived_month, coalesce(a.review_reasons, '{}')::text[] AS review_reasons, a.review_note,
  y.elsewhere::bool AS paid_elsewhere,
  EXISTS (SELECT 1 FROM profile p WHERE p.root = n.root AND p.employed)::bool AS employed,
  coalesce(f.contracted, false)::bool AS contracted, coalesce(f.long_in_year, false)::bool AS long_in_year, coalesce(f.long_now, false)::bool AS long_now,
  coalesce(f.elsewhere_now AND NOT f.here_now, false)::bool AS moved
FROM person n JOIN hrm.employees e ON e.id = n.id JOIN pay y ON y.root = n.root
  LEFT JOIN authorised a ON a.root = n.root LEFT JOIN other o ON o.root = n.root LEFT JOIN fact f ON f.root = n.root
ORDER BY lower(e.code);

-- name: PayDates :many
-- Every payroll of the legal entity not cancelled, by period, with when it pays; locks is
-- the one that closed its period, without which the period is missing whatever else was paid.
SELECT p.id, d.number, p.kind, p.period_start, p.pay_date, (d.status = 'posted')::bool AS posted,
  coalesce(pp.posted_payroll_id = p.id, false)::bool AS locks
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
  LEFT JOIN hrm.payroll_periods pp ON pp.legal_entity_id = d.legal_entity_id AND pp.period_start = p.period_start
WHERE d.legal_entity_id = @legal_entity_id AND d.status <> 'cancelled'
ORDER BY p.period_start, p.id;

-- name: PITLineClasses :many
SELECT c.payroll_id, c.employee_id, c.data, u.name AS created_by, c.created_at
FROM hrm.pit_line_classes c JOIN iam.users u ON u.id = c.created_by WHERE c.payroll_id = ANY(@payroll_ids::bigint[]);

-- name: SavePITLineClass :exec
INSERT INTO hrm.pit_line_classes (payroll_id, employee_id, data, created_by) VALUES (@payroll_id, @employee_id, @data, @created_by)
ON CONFLICT (payroll_id, employee_id) DO UPDATE SET data = excluded.data, created_by = excluded.created_by, created_at = now();

-- name: DeletePITAuthorisations :exec
DELETE FROM hrm.pit_authorisations WHERE legal_entity_id = $1 AND year = $2;

-- name: InsertPITAuthorisations :exec
-- One element a person: arrived_months 0 and review_notes empty for none, review_reasons joined by commas.
INSERT INTO hrm.pit_authorisations (employee_id, year, legal_entity_id, finalised_on, other_income, arrived_month, review_reasons, review_note)
SELECT unnest(@employee_ids::bigint[]), @year::int, @legal_entity_id, @finalised_on::date, unnest(@other_incomes::text[]),
  nullif(unnest(@arrived_months::int[]), 0), string_to_array(unnest(@review_reasons::text[]), ','), nullif(unnest(@review_notes::text[]), '');
