-- What a contract is by law, which its name does not tell. Null: nobody said yet.
ALTER TABLE hrm.contract_types ADD COLUMN category text CHECK (category IN ('employment', 'probation', 'service'));

-- Null: nobody said, as on contracts from before it was asked.
ALTER TABLE hrm.contracts ADD COLUMN part_time boolean;

-- What an employee states that no document in mmerp tells, such as a pension or insurance paid
-- through another employer. Never edited: a new statement is a new row, and the latest one of the
-- latest start holds. data is encrypted as a whole (AAD hrm.employee_facts.data).
CREATE TABLE hrm.employee_facts (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id bigint NOT NULL REFERENCES hrm.employees ON DELETE CASCADE,
    key         text NOT NULL,
    data        bytea NOT NULL,
    from_date   date NOT NULL,
    created_by  bigint NOT NULL REFERENCES iam.users,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX employee_facts_in_force_idx ON hrm.employee_facts (employee_id, key, from_date DESC, id DESC);
