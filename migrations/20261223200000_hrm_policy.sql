-- Policy bundles this installation has computed with, as shipped: never edited, so what a
-- customer changed can always be told from what the bundle said.
CREATE TABLE hrm.policy_bundles (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    publisher    text NOT NULL,
    country      text NOT NULL,
    revision     text NOT NULL,
    digest       text NOT NULL,
    content      jsonb NOT NULL,
    installed_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (country, digest)
);

-- A customer's own value of a param, over the bundle's of the same date or as a version of its
-- own. No row means the bundle's value is inherited. A row stands even where it equals the
-- bundle: keeping a value on purpose and never having touched it are different.
CREATE TABLE hrm.policy_changes (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    object_id      text NOT NULL,
    -- Empty: the whole country.
    jurisdiction   text NOT NULL DEFAULT '',
    effective_from date NOT NULL,
    -- {"value": "0.08"} or {"brackets": [{"upper": "10000000", "rate": "0.05"}, {"rate": "0.1"}]}.
    content        jsonb NOT NULL CHECK ((content ? 'value') <> (content ? 'brackets')),
    -- legacy_unknown: found in hrm.legal_params without a trace of who set it.
    origin         text NOT NULL CHECK (origin IN ('user', 'legacy_unknown')),
    changed_by     bigint REFERENCES iam.users,
    changed_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (object_id, jurisdiction, effective_from)
);

-- The rules a payroll was computed with, resolved, each value with where it came from; null for
-- payrolls computed before this. It names no person and no pay.
ALTER TABLE hrm.payrolls ADD COLUMN policy jsonb;

-- hrm.legal_params mixed the values it was seeded with and the customer's. They are told apart
-- by evidence, not by value: the app has audited every save. The table is no longer read; a
-- later release drops it.
WITH seeded (key, effective_from, value) AS (VALUES
    ('base_salary', date '2026-01-01', '2340000'),
    ('base_salary', '2026-07-01', '2530000'),
    ('min_wage_region_1', '2026-01-01', '5310000'),
    ('min_wage_region_2', '2026-01-01', '4730000'),
    ('min_wage_region_3', '2026-01-01', '4140000'),
    ('min_wage_region_4', '2026-01-01', '3700000'),
    ('si_employee', '2026-01-01', '0.08'),
    ('hi_employee', '2026-01-01', '0.015'),
    ('ui_employee', '2026-01-01', '0.01'),
    ('si_employer', '2026-01-01', '0.175'),
    ('hi_employer', '2026-01-01', '0.03'),
    ('ui_employer', '2026-01-01', '0.01'),
    ('union_employer', '2026-01-01', '0.02'),
    ('insurance_cap_multiplier', '2026-01-01', '20'),
    ('personal_deduction', '2026-01-01', '15500000'),
    ('dependent_deduction', '2026-01-01', '6200000'),
    ('pit_brackets', '2026-01-01', '[[10000000,0.05],[30000000,0.1],[60000000,0.2],[100000000,0.3],[null,0.35]]'),
    ('ot_exempt_hours_month', '2026-01-01', '40'),
    ('ot_exempt_hours_year', '2026-01-01', '200'),
    ('ot_hours_per_day', '2026-01-01', '8'),
    ('insurance_skip_days', '2026-01-01', '14')
), told AS (
    SELECT p.key, p.effective_from, p.value, a.id IS NOT NULL AS saved, a.actor_id, a.at,
           s.key IS NOT NULL AS untouched
    FROM hrm.legal_params p
    LEFT JOIN LATERAL (
        SELECT l.id, l.actor_id, l.at FROM audit.log l
        WHERE l.action = 'hrm.legal_param_changed' AND l.data->>'key' = p.key
          AND l.data->>'effective_from' = to_char(p.effective_from, 'YYYY-MM-DD')
        ORDER BY l.id DESC LIMIT 1
    ) a ON true
    LEFT JOIN seeded s ON s.key = p.key AND s.effective_from = p.effective_from AND s.value = p.value
), moved AS (
    INSERT INTO hrm.policy_changes (object_id, jurisdiction, effective_from, content, origin, changed_by, changed_at)
    SELECT 'vn.' || regexp_replace(key, '_region_[1-4]$', ''),
           coalesce('vn.r' || substring(key FROM '_region_([1-4])$'), ''),
           effective_from,
           CASE WHEN key = 'pit_brackets' THEN jsonb_build_object('brackets', (
                    SELECT jsonb_agg(jsonb_strip_nulls(jsonb_build_object('upper', step->>0, 'rate', step->>1)) ORDER BY n)
                    FROM jsonb_array_elements(value::jsonb) WITH ORDINALITY AS steps (step, n)))
                ELSE jsonb_build_object('value', value) END,
           CASE WHEN saved THEN 'user' ELSE 'legacy_unknown' END,
           (SELECT u.id FROM iam.users u WHERE u.id = actor_id), coalesce(at, now())
    FROM told WHERE saved OR NOT untouched
)
INSERT INTO audit.log (action, data)
SELECT 'hrm.legal_params_moved', jsonb_build_object(
    'inherited', count(*) FILTER (WHERE untouched AND NOT saved),
    'user', count(*) FILTER (WHERE saved),
    'legacy_unknown', count(*) FILTER (WHERE NOT saved AND NOT untouched))
FROM told HAVING count(*) FILTER (WHERE saved OR NOT untouched) > 0;
