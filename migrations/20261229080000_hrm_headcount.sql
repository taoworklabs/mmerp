-- How many people the legal entity insured in the month, as the payroll counted them, and what that
-- made of it. Encrypted (AAD hrm.payrolls.headcount): among few people a count tells of one.
ALTER TABLE hrm.payrolls ADD COLUMN headcount bytea;

-- What someone said of a legal entity's month: how many people it insured, where no payroll here
-- tells, or that a closed payroll whose rate has turned out otherwise was put right outside. Never
-- edited: the latest row of a month holds.
CREATE TABLE hrm.legal_entity_months (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    legal_entity_id bigint NOT NULL REFERENCES iam.org_units,
    month           date NOT NULL CHECK (extract(day FROM month) = 1),
    least           integer CHECK (least >= 0),
    most            integer CHECK (most >= least),
    payroll_id      bigint REFERENCES hrm.payrolls ON DELETE CASCADE,
    classes         text,
    basis           text NOT NULL CHECK (basis <> ''),
    confirmed_by    bigint NOT NULL REFERENCES iam.users,
    confirmed_at    timestamptz NOT NULL DEFAULT now(),
    CHECK ((least IS NULL) = (most IS NULL) AND (payroll_id IS NULL) = (classes IS NULL) AND (least IS NULL) <> (payroll_id IS NULL))
);

CREATE INDEX legal_entity_months_idx ON hrm.legal_entity_months (legal_entity_id, month, id DESC);
