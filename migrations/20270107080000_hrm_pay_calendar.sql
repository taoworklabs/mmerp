-- When a legal entity pays its monthly payrolls: by a rule, in versions from a period on, and on a
-- day of its own for a period that differs. The days are worked out when read, never stored.
CREATE TABLE hrm.pay_day_rules (
    legal_entity_id bigint NOT NULL REFERENCES iam.org_units,
    from_period     date NOT NULL CHECK (extract(day FROM from_period) = 1),
    months_after    smallint NOT NULL CHECK (months_after BETWEEN 0 AND 2),
    day             smallint CHECK (day BETWEEN 1 AND 31), -- null: the month's last
    when_off        text NOT NULL CHECK (when_off IN ('earlier', 'later', 'keep')),
    PRIMARY KEY (legal_entity_id, from_period)
);

CREATE TABLE hrm.pay_days (
    legal_entity_id bigint NOT NULL REFERENCES iam.org_units,
    period_start    date NOT NULL CHECK (extract(day FROM period_start) = 1),
    pay_date        date NOT NULL CHECK (pay_date >= period_start),
    reason          text NOT NULL CHECK (reason <> ''),
    PRIMARY KEY (legal_entity_id, period_start)
);
