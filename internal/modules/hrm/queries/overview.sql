-- name: OpenTimesheetUnits :many
-- Org units with an employee at the end of the period, employed during it, and no posted
-- timesheet for it: theirs, where they are on timesheets of their own.
SELECT DISTINCT w.org_unit_id FROM hrm.employees e
JOIN LATERAL (
    SELECT h.org_unit_id FROM hrm.work_history h
    WHERE h.employee_id = e.id AND (h.from_date IS NULL OR h.from_date <= @period_end::date)
    ORDER BY h.from_date DESC NULLS LAST LIMIT 1
) w ON true
WHERE e.hire_date <= @period_end::date AND (e.termination_date IS NULL OR e.termination_date >= @period_start::date)
  AND NOT EXISTS (SELECT 1 FROM hrm.timesheets t JOIN record.documents d ON d.id = t.id
                  WHERE t.period_start = @period_start AND d.status = 'posted'
                    AND CASE WHEN EXISTS (SELECT 1 FROM hrm.own_timesheets o WHERE o.employee_id = e.id AND o.period_start = @period_start)
                        THEN t.employee_id = e.id ELSE t.org_unit_id = w.org_unit_id AND t.employee_id IS NULL END);

-- name: OpenPayrollEntities :many
-- Legal entities with an employee under a posted original contract over the period (as
-- PayrollEmployees) and no posted payroll for it.
SELECT DISTINCT d.legal_entity_id FROM hrm.employees e
JOIN hrm.contracts c ON c.employee_id = e.id AND c.parent_id IS NULL
JOIN record.documents d ON d.id = c.id AND d.status = 'posted'
WHERE e.hire_date <= @period_end::date AND (e.termination_date IS NULL OR e.termination_date >= @period_start::date)
  AND c.start_date <= @period_end AND (c.end_date IS NULL OR c.end_date >= @period_start)
  AND NOT EXISTS (SELECT 1 FROM hrm.payroll_periods p
                  WHERE p.legal_entity_id = d.legal_entity_id AND p.period_start = @period_start AND p.posted_payroll_id IS NOT NULL);
