-- What a legal entity paid before it used mmerp, in the year it starts: what the tax of its first month,
-- its tax returns and its first insurance list stand on. A document, not a payroll: it computes, locks
-- and books nothing. A legal entity has one in force; first_period is its first payroll here.
CREATE TABLE hrm.payroll_openings (
    id              bigint PRIMARY KEY REFERENCES record.documents DEFERRABLE INITIALLY DEFERRED,
    first_period    date NOT NULL CHECK (first_period = date_trunc('month', first_period)),
    -- Nobody was paid in the year before the first payroll here.
    nothing_paid    boolean NOT NULL DEFAULT false
);

-- What someone was paid in a calendar month, of one tax class. The amounts are one encrypted JSON
-- (AAD hrm.payroll_opening_pays.data).
CREATE TABLE hrm.payroll_opening_pays (
    opening_id  bigint NOT NULL REFERENCES hrm.payroll_openings ON DELETE CASCADE,
    employee_id bigint NOT NULL REFERENCES hrm.employees,
    month       date NOT NULL CHECK (month = date_trunc('month', month)),
    class       text NOT NULL CHECK (class IN ('progressive', 'flat', 'non_resident')),
    data        bytea NOT NULL,
    PRIMARY KEY (opening_id, employee_id, month, class)
);
CREATE INDEX payroll_opening_pays_employee_id_idx ON hrm.payroll_opening_pays (employee_id);

-- What else is carried over of someone: the insured salary of the month before the first payroll here,
-- the overtime hours of the year. One encrypted JSON (AAD hrm.payroll_opening_people.data).
CREATE TABLE hrm.payroll_opening_people (
    opening_id  bigint NOT NULL REFERENCES hrm.payroll_openings ON DELETE CASCADE,
    employee_id bigint NOT NULL REFERENCES hrm.employees,
    data        bytea NOT NULL,
    PRIMARY KEY (opening_id, employee_id)
);
CREATE INDEX payroll_opening_people_employee_id_idx ON hrm.payroll_opening_people (employee_id);
