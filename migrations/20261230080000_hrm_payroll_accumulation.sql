-- The last day of the latest window the rules of a payroll add payments up in, so later ones are read
-- for it; null when its rules go payment by payment. It is the same for everyone paid: whose pay was
-- added up is only in the encrypted lines.
ALTER TABLE hrm.payrolls ADD COLUMN adds_up_to date;

CREATE INDEX payroll_lines_employee_id_idx ON hrm.payroll_lines (employee_id);

-- What someone chose for tax withheld beyond what is due, where the law leaves it open. data is one
-- encrypted JSON (AAD hrm.payroll_over_withheld.data): the choice and the note it rests on.
CREATE TABLE hrm.payroll_over_withheld (
    payroll_id  bigint NOT NULL REFERENCES hrm.payrolls ON DELETE CASCADE,
    employee_id bigint NOT NULL REFERENCES hrm.employees,
    element     text NOT NULL,
    data        bytea NOT NULL,
    created_by  bigint NOT NULL REFERENCES iam.users,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (payroll_id, employee_id, element)
);
