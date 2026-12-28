-- The tax class someone confirmed for a closed payroll line whose rules told none, where a contract
-- or a statement says it may not be the progressive one. It changes no amount, only which part of
-- the tax returns the line is in. data is one encrypted JSON (AAD hrm.pit_line_classes.data): the
-- class, the signs it answers and the note it rests on.
CREATE TABLE hrm.pit_line_classes (
    payroll_id  bigint NOT NULL REFERENCES hrm.payrolls ON DELETE CASCADE,
    employee_id bigint NOT NULL REFERENCES hrm.employees,
    data        bytea NOT NULL,
    created_by  bigint NOT NULL REFERENCES iam.users,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (payroll_id, employee_id)
);
