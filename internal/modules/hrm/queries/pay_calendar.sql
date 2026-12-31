-- name: PayDayRules :many
SELECT legal_entity_id, from_period, months_after, day, when_off FROM hrm.pay_day_rules WHERE legal_entity_id = ANY(@ids::bigint[]) ORDER BY from_period;

-- name: SavePayDayRule :exec
INSERT INTO hrm.pay_day_rules (legal_entity_id, from_period, months_after, day, when_off) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (legal_entity_id, from_period) DO UPDATE SET months_after = excluded.months_after, day = excluded.day, when_off = excluded.when_off;

-- name: DeletePayDayRule :execrows
DELETE FROM hrm.pay_day_rules WHERE legal_entity_id = $1 AND from_period = $2;

-- name: PayDays :many
SELECT legal_entity_id, period_start, pay_date, reason FROM hrm.pay_days WHERE legal_entity_id = ANY(@ids::bigint[]) ORDER BY period_start;

-- name: SavePayDay :exec
INSERT INTO hrm.pay_days (legal_entity_id, period_start, pay_date, reason) VALUES ($1, $2, $3, $4)
ON CONFLICT (legal_entity_id, period_start) DO UPDATE SET pay_date = excluded.pay_date, reason = excluded.reason;

-- name: DeletePayDay :execrows
DELETE FROM hrm.pay_days WHERE legal_entity_id = $1 AND period_start = $2;

-- name: MonthlyPayrolls :many
-- The monthly payrolls of a legal entity not cancelled, by period, the one that closed it first, then
-- the latest made.
SELECT p.id, d.number, d.status, p.period_start, p.pay_date
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
WHERE d.legal_entity_id = @legal_entity_id AND d.status <> 'cancelled' AND p.kind = 'monthly'
ORDER BY p.period_start, d.status <> 'posted', p.id DESC;

-- name: OpenPayDates :many
-- When the last monthly payroll made and not closed pays, for each of the legal entities and period since
-- one that has any.
SELECT DISTINCT ON (d.legal_entity_id, p.period_start) d.legal_entity_id::bigint AS legal_entity_id, p.period_start, p.pay_date
FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
WHERE d.legal_entity_id = ANY(@ids::bigint[]) AND d.status IN ('draft', 'pending_approval') AND p.kind = 'monthly' AND p.period_start >= @from_period::date
ORDER BY d.legal_entity_id, p.period_start, p.id DESC;
