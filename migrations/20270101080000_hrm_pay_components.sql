-- What the company pays beside what the contract and the attendance come to: bonuses, gifts. Tenant
-- wide. An exempt one says on what ground.
CREATE TABLE hrm.pay_components (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name    text NOT NULL,
    taxable boolean NOT NULL,
    basis   text,
    active  boolean NOT NULL DEFAULT true,
    CHECK (taxable = (basis IS NULL))
);

CREATE UNIQUE INDEX pay_components_name_key ON hrm.pay_components (lower(name));

-- What an employee gets of a component on a payroll. The amount and the note are one encrypted JSON
-- (AAD hrm.payroll_entries.data).
CREATE TABLE hrm.payroll_entries (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    payroll_id   bigint NOT NULL REFERENCES hrm.payrolls ON DELETE CASCADE,
    employee_id  bigint NOT NULL REFERENCES hrm.employees,
    component_id bigint NOT NULL REFERENCES hrm.pay_components,
    data         bytea NOT NULL,
    UNIQUE (payroll_id, employee_id, component_id)
);

CREATE INDEX payroll_entries_component_id_idx ON hrm.payroll_entries (component_id);
