-- What someone confirmed about a legal entity that a statutory value turns on. Never edited: a
-- new answer is a new row, and the latest one of the latest start holds.
CREATE TABLE hrm.legal_entity_facts (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    legal_entity_id bigint NOT NULL REFERENCES iam.org_units,
    key             text NOT NULL,
    value           jsonb NOT NULL,
    from_date       date NOT NULL,
    basis           text NOT NULL CHECK (basis <> ''),
    confirmed_by    bigint NOT NULL REFERENCES iam.users,
    confirmed_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX legal_entity_facts_in_force_idx ON hrm.legal_entity_facts (legal_entity_id, key, from_date DESC, id DESC);
