-- A leaving payment pays one person who left all their last month owes them, before the monthly payroll
-- of the period closes.
ALTER TABLE hrm.payrolls DROP CONSTRAINT payrolls_kind_check, DROP CONSTRAINT payrolls_separate_period_check;
ALTER TABLE hrm.payrolls ADD COLUMN employee_id bigint REFERENCES hrm.employees,
    ADD CONSTRAINT payrolls_kind_check CHECK (kind IN ('monthly', 'separate', 'leaving')),
    ADD CONSTRAINT payrolls_separate_period_check CHECK (kind <> 'separate' OR pay_date BETWEEN period_start AND period_end),
    ADD CONSTRAINT payrolls_leaving_employee_check CHECK ((kind = 'leaving') = (employee_id IS NOT NULL));
CREATE INDEX payrolls_employee_id_idx ON hrm.payrolls (employee_id) WHERE employee_id IS NOT NULL;

-- Whose period a closed leaving payment has paid: what payroll_periods.posted_payroll_id is to a legal
-- entity, for one person. The monthly payroll of the period leaves them out.
CREATE TABLE hrm.payroll_settlements (
    employee_id     bigint NOT NULL REFERENCES hrm.employees,
    period_start    date NOT NULL,
    period_end      date NOT NULL,
    legal_entity_id bigint NOT NULL REFERENCES iam.org_units,
    payroll_id      bigint NOT NULL UNIQUE REFERENCES hrm.payrolls,
    PRIMARY KEY (employee_id, period_start)
);
CREATE INDEX payroll_settlements_legal_entity_idx ON hrm.payroll_settlements (legal_entity_id, period_start);

-- The leaving payments a monthly payroll was computed around: whom it counts and books, and does not pay.
ALTER TABLE hrm.payrolls ADD COLUMN settled bigint[] NOT NULL DEFAULT '{}';

-- A timesheet of one person who leaves, posted before their unit's. The unit's then leaves them out.
ALTER TABLE hrm.timesheets ADD COLUMN employee_id bigint REFERENCES hrm.employees;
DROP INDEX hrm.timesheets_org_unit_period_key;
CREATE UNIQUE INDEX timesheets_org_unit_period_key ON hrm.timesheets (org_unit_id, period_start) WHERE active AND employee_id IS NULL;
CREATE UNIQUE INDEX timesheets_employee_period_key ON hrm.timesheets (employee_id, period_start) WHERE active AND employee_id IS NOT NULL;

-- Who had a timesheet of their own in a month: from then on only such a one counts for them there, and
-- no unit's. Kept when it is cancelled or deleted, or a unit's posted without them would pay no days.
CREATE TABLE hrm.own_timesheets (
    employee_id  bigint NOT NULL REFERENCES hrm.employees,
    period_start date NOT NULL,
    PRIMARY KEY (employee_id, period_start)
);
