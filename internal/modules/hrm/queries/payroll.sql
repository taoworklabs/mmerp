-- name: EnsurePayrollLock :exec
INSERT INTO hrm.payroll_locks (legal_entity_id) VALUES ($1) ON CONFLICT DO NOTHING;

-- name: SharePayrollLock :exec
SELECT legal_entity_id FROM hrm.payroll_locks WHERE legal_entity_id = $1 FOR SHARE;

-- name: ClosedPeriods :many
-- Closed periods of the legal entity overlapping [@from, @to]; a null @to is open-ended.
SELECT period_start, period_end FROM hrm.payroll_periods
WHERE legal_entity_id = @legal_entity_id AND posted_payroll_id IS NOT NULL
  AND period_end >= @from_date::date AND (sqlc.narg(to_date)::date IS NULL OR period_start <= sqlc.narg(to_date))
ORDER BY period_start;

-- name: Settlements :many
-- Leaving payments closed for periods overlapping [@from, @to], a null @to being open-ended: those of
-- an employee, or of anyone in the legal entity.
SELECT s.employee_id, s.payroll_id, d.number FROM hrm.payroll_settlements s JOIN record.documents d ON d.id = s.payroll_id
WHERE s.legal_entity_id = @legal_entity_id AND (sqlc.narg(employee_id)::bigint IS NULL OR s.employee_id = sqlc.narg(employee_id))
  AND s.period_end >= @from_date::date AND (sqlc.narg(to_date)::date IS NULL OR s.period_start <= sqlc.narg(to_date))
ORDER BY d.number;

-- name: SettledIn :many
-- Whom leaving payments have paid for a period of a legal entity.
SELECT s.employee_id, s.payroll_id, d.number, e.code, e.full_name, e.org_unit_id, e.termination_date, p.pay_date, p.headcount
FROM hrm.payroll_settlements s JOIN hrm.payrolls p ON p.id = s.payroll_id JOIN record.documents d ON d.id = p.id JOIN hrm.employees e ON e.id = s.employee_id
WHERE s.legal_entity_id = @legal_entity_id AND s.period_start = @period_start ORDER BY lower(e.code);

-- name: LeavingPayments :many
-- Leaving payments and whom they pay.
SELECT p.id, d.number, p.pay_date, p.headcount, e.id AS employee_id, e.code, e.full_name, e.org_unit_id, e.termination_date
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id JOIN hrm.employees e ON e.id = p.employee_id
WHERE p.id = ANY(@ids::bigint[]) ORDER BY lower(e.code);

-- name: AddSettlement :exec
INSERT INTO hrm.payroll_settlements (employee_id, period_start, period_end, legal_entity_id, payroll_id)
VALUES (@employee_id, @period_start, @period_end, @legal_entity_id, @payroll_id);

-- name: DeleteSettlement :exec
DELETE FROM hrm.payroll_settlements WHERE payroll_id = $1;

-- name: LeavingPaymentsOf :many
-- The leaving payments of an employee for a period that are not cancelled.
SELECT p.id, d.number FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
WHERE p.employee_id = @employee_id AND p.period_start = @period_start AND d.status <> 'cancelled' ORDER BY d.number;

-- name: OtherProfileInPeriod :one
-- Whether the legal entity employs the person on another profile in the period too: their insurance is
-- of both.
SELECT EXISTS (SELECT 1 FROM hrm.employees me JOIN hrm.employees e ON e.person_id = me.person_id AND e.id <> me.id
                 JOIN hrm.contracts c ON c.employee_id = e.id AND c.parent_id IS NULL
                 JOIN record.documents d ON d.id = c.id AND d.status = 'posted' AND d.legal_entity_id = @legal_entity_id
               WHERE me.id = @employee_id
                 AND e.hire_date <= @period_end::date AND (e.termination_date IS NULL OR e.termination_date >= @period_start::date));

-- name: SettledOnTimesheet :many
-- Leaving payments closed on what a unit's timesheet says of the person: those with none of their own.
SELECT s.payroll_id, d.number FROM hrm.payroll_settlements s JOIN record.documents d ON d.id = s.payroll_id
  JOIN hrm.timesheets t ON t.id = @timesheet_id AND t.period_start = s.period_start
WHERE NOT EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = s.employee_id AND o.period_start = s.period_start)
  AND (EXISTS (SELECT 1 FROM hrm.timesheet_lines l WHERE l.timesheet_id = t.id AND l.employee_id = s.employee_id)
       OR t.org_unit_id = (SELECT h.org_unit_id FROM hrm.work_history h
                           WHERE h.employee_id = s.employee_id AND (h.from_date IS NULL OR h.from_date <= t.period_end)
                           ORDER BY h.from_date DESC NULLS LAST LIMIT 1))
ORDER BY d.number;

-- name: ClosedPeriodsPaid :many
-- Periods of the legal entity's closed payrolls paid in [@from_date, @to_date]; a null @to_date is
-- open-ended.
SELECT DISTINCT p.period_start, p.period_end FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
WHERE d.legal_entity_id = @legal_entity_id AND d.status = 'posted'
  AND p.pay_date >= @from_date::date AND (sqlc.narg(to_date)::date IS NULL OR p.pay_date <= sqlc.narg(to_date))
ORDER BY p.period_start;

-- name: ClosedPayrollsPaying :many
-- The closed payrolls of the legal entity paid from a day on with a line of the person an employee
-- is: of that profile, or of one before it, whose pay goes by the contract they are under now.
WITH RECURSIVE own (id, previous_id) AS (
    SELECT e.id, e.previous_id FROM hrm.employees e WHERE e.id = @employee_id
    UNION ALL
    SELECT e.id, e.previous_id FROM own o JOIN hrm.employees e ON e.id = o.previous_id
)
SELECT p.id, d.number, p.kind, p.period_start, p.period_end, p.pay_date, p.policy, l.employee_id AS paid_id, l.data
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
  JOIN hrm.payroll_lines l ON l.payroll_id = p.id JOIN own ON own.id = l.employee_id
WHERE d.legal_entity_id = @legal_entity_id AND d.status = 'posted' AND p.pay_date >= @from_date::date
ORDER BY p.pay_date, p.id, l.employee_id;

-- name: PayrollPolicies :many
SELECT id, policy FROM hrm.payrolls WHERE id = ANY(@ids::bigint[]) AND policy IS NOT NULL;

-- name: PaidSameMonth :many
-- Monthly payrolls of the legal entity's other periods paid in the month of @pay_date. A separate
-- one is paid only where the rules add payments up.
SELECT p.id, d.number, p.period_start FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
WHERE d.legal_entity_id = @legal_entity_id AND d.status <> 'cancelled' AND p.kind = 'monthly' AND p.period_start <> @period_start
  AND date_trunc('month', p.pay_date) = date_trunc('month', @pay_date::date)
ORDER BY p.period_start, p.id;

-- name: CreatePayroll :exec
INSERT INTO hrm.payrolls (id, kind, period_start, period_end, pay_date, employee_id) VALUES ($1, $2, $3, $4, $5, $6);

-- name: SetPayDate :exec
-- The payroll counts as not computed until it is computed again.
UPDATE hrm.payrolls SET pay_date = @pay_date, period_start = @period_start, period_end = @period_end, computed_at = NULL WHERE id = @id;

-- name: GetPayroll :one
SELECT p.*, d.legal_entity_id, u.name AS legal_entity_name
FROM hrm.payrolls p
JOIN record.documents d ON d.id = p.id
JOIN iam.org_units u ON u.id = d.legal_entity_id
WHERE p.id = $1;

-- name: DeletePayroll :exec
DELETE FROM hrm.payrolls WHERE id = $1;

-- name: PayrollListBase :many
-- data:base
SELECT p.id, d.number, d.status, p.kind, d.legal_entity_id, u.name AS legal_entity_name,
       p.period_start, p.period_end, p.pay_date, p.computed_at,
       p.employee_id, e.code AS employee_code, e.full_name AS employee_name, e.org_unit_id AS employee_unit_id, e.termination_date
FROM hrm.payrolls p
JOIN record.documents d ON d.id = p.id
JOIN iam.org_units u ON u.id = d.legal_entity_id
LEFT JOIN hrm.employees e ON e.id = p.employee_id;

-- name: SavePayrollResult :exec
UPDATE hrm.payrolls SET computed_at = now(), inputs_hash = @inputs_hash, policy = @policy, headcount = @headcount, adds_up_to = @adds_up_to, settled = @settled WHERE id = @id;

-- name: ClearPayrollComputed :exec
UPDATE hrm.payrolls SET computed_at = NULL WHERE id = $1;

-- name: DeletePayrollLines :exec
DELETE FROM hrm.payroll_lines WHERE payroll_id = $1;

-- name: InsertPayrollLine :exec
INSERT INTO hrm.payroll_lines (payroll_id, employee_id, org_unit_id, data) VALUES ($1, $2, $3, $4);

-- name: PayrollLines :many
SELECT l.employee_id, l.org_unit_id, l.data, e.code, e.full_name
FROM hrm.payroll_lines l JOIN hrm.employees e ON e.id = l.employee_id
WHERE l.payroll_id = $1 ORDER BY lower(e.code);

-- name: PayrollEmployeesAmong :many
SELECT employee_id FROM hrm.payroll_lines WHERE payroll_id = @payroll_id AND employee_id = ANY(@ids::bigint[]);

-- name: DeletePayrollSources :exec
DELETE FROM hrm.payroll_sources WHERE payroll_id = $1;

-- name: InsertPayrollSources :exec
INSERT INTO hrm.payroll_sources (payroll_id, doc_type, doc_id, version)
SELECT @payroll_id::bigint, unnest(@doc_types::text[]), unnest(@doc_ids::bigint[]), unnest(@versions::int[]);

-- name: PayrollAdjustments :many
SELECT a.id, a.employee_id, a.source_period, a.data, e.code, e.full_name
FROM hrm.payroll_adjustments a JOIN hrm.employees e ON e.id = a.employee_id
WHERE a.payroll_id = $1 ORDER BY a.id;

-- name: DeletePayrollAdjustments :exec
DELETE FROM hrm.payroll_adjustments WHERE payroll_id = $1;

-- name: InsertPayrollAdjustment :exec
INSERT INTO hrm.payroll_adjustments (payroll_id, employee_id, source_period, data) VALUES ($1, $2, $3, $4);

-- name: LockPayrollLock :exec
SELECT legal_entity_id FROM hrm.payroll_locks WHERE legal_entity_id = $1 FOR UPDATE;

-- name: EnsurePayrollPeriod :exec
INSERT INTO hrm.payroll_periods (legal_entity_id, period_start, period_end) VALUES ($1, $2, $3)
ON CONFLICT (legal_entity_id, period_start) DO NOTHING;

-- name: PostedPayroll :one
SELECT posted_payroll_id FROM hrm.payroll_periods WHERE legal_entity_id = $1 AND period_start = $2;

-- name: SetPostedPayroll :exec
UPDATE hrm.payroll_periods SET posted_payroll_id = $3 WHERE legal_entity_id = $1 AND period_start = $2;

-- name: PayrollEmployees :many
-- Employees of the period: a posted original contract with the legal entity overlapping it,
-- employed during it; and anyone with an adjustment or an entry on the payroll. A separate payroll
-- has only these; a leaving payment has only the one it is of, and once it is closed the monthly
-- payroll of the period leaves them out. The org unit is the one they were in at the end of the period, which carries the
-- whole period.
SELECT e.id, e.code, e.full_name, w.org_unit_id, e.hire_date, e.termination_date
FROM hrm.employees e
JOIN LATERAL (
    SELECT h.org_unit_id FROM hrm.work_history h
    WHERE h.employee_id = e.id AND (h.from_date IS NULL OR h.from_date <= @period_end::date)
    ORDER BY h.from_date DESC NULLS LAST LIMIT 1
) w ON true
WHERE CASE WHEN sqlc.narg(leaving)::bigint IS NOT NULL THEN e.id = sqlc.narg(leaving) ELSE (NOT @separate::bool AND e.hire_date <= @period_end::date AND (e.termination_date IS NULL OR e.termination_date >= @period_start::date)
       AND EXISTS (SELECT 1 FROM hrm.contracts c JOIN record.documents d ON d.id = c.id
                   WHERE c.employee_id = e.id AND c.parent_id IS NULL AND d.status = 'posted' AND d.legal_entity_id = @legal_entity_id
                     AND c.start_date <= @period_end AND (c.end_date IS NULL OR c.end_date >= @period_start))
       AND NOT EXISTS (SELECT 1 FROM hrm.payroll_settlements s WHERE s.employee_id = e.id AND s.period_start = @period_start))
   OR e.id IN (SELECT a.employee_id FROM hrm.payroll_adjustments a WHERE a.payroll_id = @payroll_id)
   OR e.id IN (SELECT x.employee_id FROM hrm.payroll_entries x WHERE x.payroll_id = @payroll_id) END
ORDER BY lower(e.code);

-- name: PayrollSourceDocs :many
-- Posted documents of the legal entity a payroll of [@period_start, @period_end] reads: contracts
-- and appendices in force over it, its timesheets and leave, and overtime since @year_start. Of a
-- leaving payment, only those of the one it is of: what others do makes it out of date for nothing.
SELECT d.doc_type, d.id, d.version FROM record.documents d
WHERE d.legal_entity_id = @legal_entity_id AND d.status = 'posted' AND (
       (d.doc_type = 'hrm.contract' AND EXISTS (
            SELECT 1 FROM hrm.contracts c LEFT JOIN hrm.contracts p ON p.id = c.parent_id
            WHERE c.id = d.id AND c.start_date <= @period_end::date
              AND (coalesce(p.end_date, c.end_date) IS NULL OR coalesce(p.end_date, c.end_date) >= @prev_start::date)))
    OR (d.doc_type = 'hrm.timesheet' AND EXISTS (SELECT 1 FROM hrm.timesheets t WHERE t.id = d.id AND t.period_start = @period_start::date))
    OR (d.doc_type = 'hrm.leave_request' AND EXISTS (
            SELECT 1 FROM hrm.leave_requests r WHERE r.id = d.id AND r.start_date <= @period_end AND r.end_date >= @period_start))
    OR (d.doc_type = 'hrm.overtime_request' AND EXISTS (
            SELECT 1 FROM hrm.overtime_requests o WHERE o.id = d.id AND o.date BETWEEN @year_start::date AND @period_end))
    OR (d.doc_type = 'hrm.termination' AND d.date BETWEEN @period_start::date AND @period_end)
    -- Contracts an allowance averages over: the six months before a termination in the period.
    OR (d.doc_type = 'hrm.contract' AND EXISTS (
            SELECT 1 FROM hrm.contracts c LEFT JOIN hrm.contracts p ON p.id = c.parent_id
            JOIN hrm.terminations t ON t.employee_id = c.employee_id JOIN record.documents td ON td.id = t.id
            WHERE c.id = d.id AND td.status = 'posted' AND td.date BETWEEN @period_start::date AND @period_end
              AND c.start_date <= td.date
              AND (coalesce(p.end_date, c.end_date) IS NULL
                   OR coalesce(p.end_date, c.end_date) >= (date_trunc('month', td.date) - interval '6 months')::date))))
  AND (sqlc.narg(leaving)::bigint IS NULL OR sqlc.narg(leaving) IN (
           SELECT c.employee_id FROM hrm.contracts c WHERE c.id = d.id
           UNION ALL SELECT r.employee_id FROM hrm.leave_requests r WHERE r.id = d.id
           UNION ALL SELECT o.employee_id FROM hrm.overtime_requests o WHERE o.id = d.id
           UNION ALL SELECT t.employee_id FROM hrm.terminations t WHERE t.id = d.id
           UNION ALL SELECT t.employee_id FROM hrm.timesheets t WHERE t.id = d.id)
       OR EXISTS (SELECT 1 FROM hrm.timesheets t WHERE t.id = d.id AND t.employee_id IS NULL
           AND NOT EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = sqlc.narg(leaving) AND o.period_start = t.period_start)
           AND (t.org_unit_id = sqlc.narg(unit)::bigint OR EXISTS (
                SELECT 1 FROM hrm.timesheet_lines l WHERE l.timesheet_id = t.id AND l.employee_id = sqlc.narg(leaving)))))
ORDER BY d.doc_type, d.id;

-- name: PostedTimesheetUnits :many
SELECT t.org_unit_id FROM hrm.timesheets t JOIN record.documents d ON d.id = t.id
WHERE d.status = 'posted' AND t.period_start = $1 AND t.employee_id IS NULL;

-- name: OrgUnitNames :many
SELECT id, name FROM iam.org_units WHERE id = ANY(@ids::bigint[]) ORDER BY name;

-- name: PayrollWorkedDays :many
-- Someone with a timesheet of their own is paid by that one only.
SELECT l.employee_id, l.date, l.days::text AS days
FROM hrm.timesheet_lines l JOIN hrm.timesheets t ON t.id = l.timesheet_id JOIN record.documents d ON d.id = t.id
WHERE d.status = 'posted' AND t.period_start = @period_start AND l.employee_id = ANY(@ids::bigint[])
  AND (t.employee_id IS NOT NULL OR NOT EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = l.employee_id AND o.period_start = t.period_start))
ORDER BY l.employee_id, l.date;

-- name: PayrollLeaves :many
SELECT r.employee_id, r.start_date, r.end_date, r.days::text AS days, t.paid, r.start_half
FROM hrm.leave_requests r JOIN hrm.leave_types t ON t.id = r.leave_type_id JOIN record.documents d ON d.id = r.id
WHERE d.status = 'posted' AND r.employee_id = ANY(@ids::bigint[]) AND r.start_date <= @period_end::date AND r.end_date >= @period_start::date
ORDER BY r.employee_id, r.start_date, r.id;

-- name: PayrollOvertime :many
SELECT o.employee_id, o.date, o.day_kind, o.day_hours::text AS day_hours, o.night_hours::text AS night_hours
FROM hrm.overtime_requests o JOIN record.documents d ON d.id = o.id
WHERE d.status = 'posted' AND o.employee_id = ANY(@ids::bigint[]) AND o.date BETWEEN @year_start::date AND @period_end::date
ORDER BY o.employee_id, o.date, o.id;

-- name: PayrollContracts :many
-- Posted contracts and appendices with the legal entity of the employees that may be in force
-- from @prev_start to @period_end; an appendix runs to its original's end.
SELECT c.id, c.employee_id, c.parent_id, c.start_date, coalesce(p.end_date, c.end_date) AS end_date, c.terms, c.part_time, t.category
FROM hrm.contracts c JOIN record.documents d ON d.id = c.id LEFT JOIN hrm.contracts p ON p.id = c.parent_id
  JOIN hrm.contract_types t ON t.id = c.contract_type_id
WHERE d.status = 'posted' AND d.legal_entity_id = @legal_entity_id AND c.employee_id = ANY(@ids::bigint[]) AND c.start_date <= @period_end::date
  AND (coalesce(p.end_date, c.end_date) IS NULL OR coalesce(p.end_date, c.end_date) >= @prev_start::date)
ORDER BY c.employee_id, c.start_date, c.id;

-- name: PayrollContractKinds :many
-- What the posted contracts in force over the period are by law, as far as it was stated: a contract
-- type may be told after the contract was posted.
SELECT c.id, t.category FROM hrm.contracts c JOIN record.documents d ON d.id = c.id JOIN hrm.contract_types t ON t.id = c.contract_type_id
WHERE d.status = 'posted' AND d.legal_entity_id = @legal_entity_id AND c.employee_id = ANY(@ids::bigint[]) AND c.parent_id IS NULL
  AND c.start_date <= @period_end::date AND (c.end_date IS NULL OR c.end_date >= @period_start::date) AND t.category IS NOT NULL
ORDER BY c.id;

-- name: PayrollFacts :many
-- The statement in force on a day of each fact of each employee: the latest to start, then the
-- latest made.
SELECT DISTINCT ON (employee_id, key) id, employee_id, key, data, from_date FROM hrm.employee_facts
WHERE employee_id = ANY(@ids::bigint[]) AND from_date <= @on_date::date
ORDER BY employee_id, key, from_date DESC, id DESC;

-- name: PayrollProfiles :many
-- Each employee's own profile, then those the same person was hired under after it.
WITH RECURSIVE own (employee_id, id, depth) AS (
    SELECT e.id, e.id, 0 FROM hrm.employees e WHERE e.id = ANY(@ids::bigint[])
    UNION ALL
    SELECT o.employee_id, n.id, o.depth + 1 FROM own o JOIN hrm.employees n ON n.previous_id = o.id
)
SELECT o.employee_id::bigint AS employee_id, e.id, e.hire_date, e.termination_date FROM own o JOIN hrm.employees e ON e.id = o.id
ORDER BY o.employee_id, o.depth;

-- name: PayrollDependents :many
SELECT employee_id, data FROM hrm.dependents WHERE employee_id = ANY(@ids::bigint[]) ORDER BY employee_id, id;

-- name: DeductedAtPrevious :many
-- The employees among @ids with a profile hired before theirs paid for the period too, by any legal
-- entity: employed in it under a posted contract.
SELECT DISTINCT x.id AS employee_id FROM hrm.employees x JOIN hrm.employees p ON p.person_id = x.person_id AND (p.hire_date, p.id) < (x.hire_date, x.id)
WHERE x.id = ANY(@ids::bigint[]) AND p.hire_date <= @period_end::date AND (p.termination_date IS NULL OR p.termination_date >= @period_start::date)
  AND EXISTS (SELECT 1 FROM hrm.contracts c JOIN record.documents d ON d.id = c.id
              WHERE c.employee_id = p.id AND c.parent_id IS NULL AND d.status = 'posted'
                AND c.start_date <= @period_end AND (c.end_date IS NULL OR c.end_date >= @period_start));

-- name: PayrollLeaveTaken :many
-- Days taken off the balance of a year, by employee; a request is of the year it starts in.
SELECT r.employee_id, sum(r.days)::text AS days
FROM hrm.leave_requests r JOIN hrm.leave_types t ON t.id = r.leave_type_id JOIN record.documents d ON d.id = r.id
WHERE d.status = 'posted' AND t.deducts_balance AND r.employee_id = ANY(@ids::bigint[])
  AND r.start_date BETWEEN make_date(@year::int, 1, 1) AND make_date(@year::int, 12, 31)
GROUP BY r.employee_id;

-- name: PayrollLeaveBalances :many
SELECT employee_id, days::text AS days FROM hrm.leave_balances WHERE employee_id = ANY(@ids::bigint[]) AND year = @year;

-- name: OrgUnitParents :many
-- The units under a legal entity with their parents, not crossing into another legal entity.
WITH RECURSIVE down AS (
    SELECT o.id, o.parent_id FROM iam.org_units o WHERE o.parent_id = @legal_entity_id AND o.kind <> 'company'
    UNION ALL
    SELECT o.id, o.parent_id FROM iam.org_units o JOIN down ON o.parent_id = down.id WHERE o.kind <> 'company'
)
SELECT down.id, down.parent_id::bigint AS parent_id FROM down;

-- name: LatestPostedPayroll :one
-- The legal entity's closed payroll of the latest period.
SELECT p.id, d.number, p.period_start, p.period_end, p.pay_date FROM hrm.payroll_periods pp
  JOIN hrm.payrolls p ON p.id = pp.posted_payroll_id JOIN record.documents d ON d.id = p.id
WHERE pp.legal_entity_id = $1 ORDER BY pp.period_start DESC LIMIT 1;

-- name: PeopleOf :many
-- Whose each profile is.
SELECT e.id AS profile, e.person_id AS person FROM hrm.employees e WHERE e.id = ANY(@ids::bigint[]);

-- name: ProfilesOf :many
-- Every profile of each person, in the order they were hired.
SELECT e.person_id AS person, e.id AS profile FROM hrm.employees e WHERE e.person_id = ANY(@people::bigint[]) ORDER BY e.person_id, e.hire_date, e.id;

-- name: AddsUpFrom :one
-- Whether another closed payroll of the legal entity added payments up in a window that ends on or
-- after a day.
SELECT EXISTS (SELECT 1 FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
               WHERE d.legal_entity_id = @legal_entity_id AND d.status = 'posted' AND p.id <> @payroll_id AND p.adds_up_to >= @from_date::date);

-- name: PaymentsBetween :many
-- Payrolls paid, or of a period that ends, in [@from_date, @to_date], or that added up in a window
-- that reaches it: the closed ones of every legal entity, and the open ones of others than
-- @legal_entity_id. The rules only of one that added up.
SELECT p.id, d.number, d.version, d.legal_entity_id, d.status, p.kind, p.period_end, p.pay_date,
       (CASE WHEN p.adds_up_to IS NOT NULL THEN p.policy END)::jsonb AS policy
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
WHERE p.id <> @payroll_id AND p.computed_at IS NOT NULL
  AND (d.status = 'posted' OR d.status <> 'cancelled' AND d.legal_entity_id <> @legal_entity_id)
  AND (p.adds_up_to >= @from_date::date AND p.period_start <= @to_date::date OR p.pay_date BETWEEN @from_date AND @to_date OR p.period_end BETWEEN @from_date AND @to_date)
  AND EXISTS (SELECT 1 FROM hrm.payroll_lines l WHERE l.payroll_id = p.id AND l.employee_id = ANY(@ids::bigint[]))
ORDER BY p.pay_date DESC, p.id DESC;

-- name: PayrollPeople :many
SELECT employee_id FROM hrm.payroll_lines WHERE payroll_id = $1 ORDER BY employee_id;

-- name: PaymentLines :many
SELECT payroll_id, employee_id, data FROM hrm.payroll_lines WHERE payroll_id = ANY(@payroll_ids::bigint[]) AND employee_id = ANY(@ids::bigint[]);

-- name: AddedUpBy :many
-- The closed payrolls computed on top of one.
SELECT d.number FROM hrm.payroll_sources s JOIN record.documents d ON d.id = s.payroll_id
WHERE s.doc_type = 'hrm.payroll' AND s.doc_id = $1 AND d.status = 'posted' ORDER BY d.number;

-- name: ProfilesBefore :many
-- The profiles the same people had before those given.
WITH RECURSIVE own (id, previous_id) AS (
    SELECT e.id, e.previous_id FROM hrm.employees e WHERE e.id = ANY(@ids::bigint[])
    UNION
    SELECT e.id, e.previous_id FROM own o JOIN hrm.employees e ON e.id = o.previous_id
)
SELECT DISTINCT previous_id::bigint AS id FROM own WHERE previous_id IS NOT NULL;

-- name: LeftUnpaid :many
-- Who left in a month that no payroll of the legal entity has closed yet: that month's payroll pays
-- their allowance and unused leave. Someone hired again may have left it on an earlier profile. A month
-- before the first one closed here was paid elsewhere.
WITH closed AS MATERIALIZED (
    SELECT period_start, period_end FROM hrm.payroll_periods WHERE legal_entity_id = @legal_entity_id AND posted_payroll_id IS NOT NULL
)
SELECT e.id, e.code, e.full_name, e.org_unit_id, e.termination_date FROM hrm.employees e
WHERE e.termination_date IS NOT NULL
  AND (e.id = ANY(@ids::bigint[]) OR e.id = ANY(@earlier::bigint[]) AND EXISTS (
          SELECT 1 FROM hrm.contracts c JOIN record.documents d ON d.id = c.id
          WHERE c.employee_id = e.id AND d.status = 'posted' AND d.legal_entity_id = @legal_entity_id))
  AND NOT EXISTS (SELECT 1 FROM closed WHERE e.termination_date BETWEEN period_start AND period_end)
  AND NOT EXISTS (SELECT 1 FROM hrm.payroll_settlements s WHERE s.employee_id = e.id AND e.termination_date BETWEEN s.period_start AND s.period_end)
  AND e.termination_date >= coalesce((SELECT min(period_start) FROM closed), e.termination_date)
ORDER BY lower(e.code);

-- name: OverWithheldChoices :many
SELECT employee_id, element, data FROM hrm.payroll_over_withheld WHERE payroll_id = $1;

-- name: SaveOverWithheldChoice :exec
INSERT INTO hrm.payroll_over_withheld (payroll_id, employee_id, element, data, created_by) VALUES (@payroll_id, @employee_id, @element, @data, @created_by)
ON CONFLICT (payroll_id, employee_id, element) DO UPDATE SET data = excluded.data, created_by = excluded.created_by, created_at = now();

-- name: ContractsOfPeople :many
-- The posted contracts in force in a period of whoever has more than one profile, with every legal
-- entity, by each of @ids that is them.
SELECT me.id AS employee_id, e.id AS profile, c.id, d.legal_entity_id, c.start_date, c.end_date, least(c.end_date, e.termination_date)::date AS last_day, t.category,
       coalesce((SELECT a.part_time FROM hrm.contracts a JOIN record.documents x ON x.id = a.id
                 WHERE a.parent_id = c.id AND x.status = 'posted' AND a.part_time IS NOT NULL AND a.start_date <= @period_end::date
                 ORDER BY a.start_date DESC, a.id DESC LIMIT 1), c.part_time, false)::boolean AS part_time
FROM hrm.employees me JOIN hrm.employees e ON e.person_id = me.person_id
  JOIN hrm.contracts c ON c.employee_id = e.id AND c.parent_id IS NULL
  JOIN record.documents d ON d.id = c.id AND d.status = 'posted' JOIN hrm.contract_types t ON t.id = c.contract_type_id
WHERE me.id = ANY(@ids::bigint[]) AND EXISTS (SELECT 1 FROM hrm.employees n WHERE n.person_id = me.person_id AND n.id <> me.id)
  AND c.start_date <= @period_end::date AND (c.end_date IS NULL OR c.end_date >= @period_start::date)
  AND (e.termination_date IS NULL OR e.termination_date >= @period_start::date AND e.termination_date >= c.start_date)
ORDER BY me.id, c.start_date, c.id;

-- name: StatedOfPeople :many
-- What the person each of @ids is last stated of a fact by a day, on any of their profiles.
SELECT DISTINCT ON (me.id) me.id AS employee_id, f.id, f.employee_id AS profile, f.data, f.from_date
FROM hrm.employees me JOIN hrm.employees e ON e.person_id = me.person_id JOIN hrm.employee_facts f ON f.employee_id = e.id
WHERE me.id = ANY(@ids::bigint[]) AND f.key = @key AND f.from_date <= @on_date::date
ORDER BY me.id, f.from_date DESC, f.id DESC;

-- name: ProfilesBeside :many
-- The profiles a person had at the same time as each of @ids: another job, not one left before.
SELECT me.id AS employee_id, e.id AS profile, e.termination_date FROM hrm.employees me JOIN hrm.employees e ON e.person_id = me.person_id AND e.id <> me.id
WHERE me.id = ANY(@ids::bigint[]) AND (me.termination_date IS NULL OR e.hire_date <= me.termination_date)
  AND (e.termination_date IS NULL OR me.hire_date <= e.termination_date)
ORDER BY me.id, e.id;

-- name: InsuredLines :many
-- The lines of the profiles on other legal entities' computed payrolls for a period, but for those that
-- only pay entries.
SELECT p.id AS payroll_id, d.legal_entity_id, (d.status = 'posted')::boolean AS closed, l.employee_id, l.data
FROM hrm.payroll_lines l JOIN hrm.payrolls p ON p.id = l.payroll_id JOIN record.documents d ON d.id = p.id
WHERE l.employee_id = ANY(@ids::bigint[]) AND d.legal_entity_id <> @legal_entity_id AND p.period_end = @period_end::date
  AND p.kind <> 'separate' AND p.computed_at IS NOT NULL AND d.status <> 'cancelled'
ORDER BY p.id, l.employee_id;

-- name: JobsElsewhere :many
-- The jobs whoever each of @ids is has beside that one, with other legal entities, under a posted
-- contract in force in [@from_date, @to_date] whose pay may take a deduction.
SELECT DISTINCT me.id AS employee_id, e.id AS profile, d.legal_entity_id
FROM hrm.employees me JOIN hrm.employees e ON e.person_id = me.person_id AND e.id <> me.id
  JOIN hrm.contracts c ON c.employee_id = e.id AND c.parent_id IS NULL
  JOIN record.documents d ON d.id = c.id AND d.status = 'posted' JOIN hrm.contract_types t ON t.id = c.contract_type_id
WHERE me.id = ANY(@ids::bigint[]) AND d.legal_entity_id <> @legal_entity_id AND t.category IS DISTINCT FROM 'service'
  AND (me.termination_date IS NULL OR e.hire_date <= me.termination_date) AND (e.termination_date IS NULL OR me.hire_date <= e.termination_date)
  AND c.start_date <= @to_date::date AND (c.end_date IS NULL OR c.end_date >= @from_date::date)
  AND (e.termination_date IS NULL OR e.termination_date >= @from_date::date)
ORDER BY me.id, e.id;
