-- The profile this one follows: the same person, rehired or moved to another legal entity after
-- leaving. Each profile keeps its own employer, dates, contracts and pay.
ALTER TABLE hrm.employees
    ADD COLUMN previous_id bigint REFERENCES hrm.employees,
    ADD CONSTRAINT employees_previous_id_key UNIQUE (previous_id),
    ADD CONSTRAINT employees_previous_id_check CHECK (previous_id <> id);
