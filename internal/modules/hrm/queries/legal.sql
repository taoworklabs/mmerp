-- name: PolicyChanges :many
-- The customer's values in force; one gone back to the bundle's has no content and is left out.
SELECT id, object_id, jurisdiction, effective_from, content, origin, created_by, document FROM hrm.policy_changes
WHERE status = 'approved' AND content IS NOT NULL
ORDER BY object_id, jurisdiction, effective_from;

-- name: PolicyChangeLog :many
-- Changes by status, newest first, with who made and decided them; one object's when given.
SELECT c.id, c.object_id, c.jurisdiction, c.effective_from, c.content, c.origin, c.kind, c.status, c.document, c.promulgated_on, c.note,
       c.created_by, a.name AS created_by_name, c.created_at, d.name AS decided_by_name, c.decided_at, c.decision_note, c.deferred_until, c.defer_reason
FROM hrm.policy_changes c LEFT JOIN iam.users a ON a.id = c.created_by LEFT JOIN iam.users d ON d.id = c.decided_by
WHERE c.status = ANY(@statuses::text[])
  AND (sqlc.narg(object_id)::text IS NULL OR (c.object_id = sqlc.narg(object_id) AND c.jurisdiction = @jurisdiction::text))
ORDER BY c.id DESC;

-- name: LockPolicyChange :one
SELECT id, object_id, jurisdiction, effective_from, content, kind, status, created_by FROM hrm.policy_changes WHERE id = $1 FOR UPDATE;

-- name: ProposePolicyChange :one
INSERT INTO hrm.policy_changes (object_id, jurisdiction, effective_from, content, origin, kind, status, document, promulgated_on, note, created_by)
VALUES (@object_id, @jurisdiction, @effective_from, @content, 'user', @kind, 'pending', @document, @promulgated_on, @note, @created_by)
RETURNING id;

-- name: DeletePolicyChange :exec
DELETE FROM hrm.policy_changes WHERE id = $1 AND status = 'pending';

-- name: ReplacePolicyChange :exec
UPDATE hrm.policy_changes SET status = 'replaced'
WHERE object_id = @object_id AND jurisdiction = @jurisdiction AND effective_from = @effective_from AND status = 'approved';

-- name: DecidePolicyChange :exec
UPDATE hrm.policy_changes SET status = @status, decided_by = @decided_by, decided_at = now(), decision_note = @decision_note
WHERE id = @id AND status = 'pending';

-- name: DeferPolicyChange :exec
UPDATE hrm.policy_changes SET deferred_until = @deferred_until, defer_reason = @defer_reason WHERE id = @id AND status = 'pending';

-- name: PolicyInForce :one
SELECT b.id, b.digest, b.content FROM hrm.policy_reviews r JOIN hrm.policy_bundles b ON b.id = r.bundle_id
WHERE r.decision = 'approved' ORDER BY r.id DESC LIMIT 1;

-- name: AnyPostedPayroll :one
-- One being closed counts itself; by then its computing has put a bundle in force, so nobody asks.
SELECT EXISTS (SELECT 1 FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id WHERE d.status = 'posted');

-- name: PolicyDeferral :one
-- The latest deferral of a bundle, by its digest.
SELECT r.until, r.reason FROM hrm.policy_reviews r JOIN hrm.policy_bundles b ON b.id = r.bundle_id
WHERE b.digest = $1 AND r.decision = 'deferred' ORDER BY r.id DESC LIMIT 1;

-- name: InstallPolicyBundle :one
-- Its id, whether or not it was there.
INSERT INTO hrm.policy_bundles AS b (publisher, country, revision, digest, content)
VALUES (@publisher, @country, @revision, @digest, @content)
ON CONFLICT (country, digest) DO UPDATE SET revision = b.revision RETURNING b.id;

-- name: ReviewPolicyBundle :exec
INSERT INTO hrm.policy_reviews (bundle_id, decision, until, reason, decided_by) VALUES (@bundle_id, @decision, @until, @reason, @decided_by);

-- name: LockPolicyReviews :exec
-- Two decisions on bundles, or a first payroll and a decision, go one after the other.
LOCK TABLE hrm.policy_reviews IN SHARE ROW EXCLUSIVE MODE;

-- name: LegalEntities :many
SELECT id FROM iam.org_units WHERE kind = 'company' ORDER BY id;

-- name: PolicyEntities :many
-- Every legal entity, with the first and last month of its closed payrolls; a leaving payment has
-- closed its month for what the legal entity answers.
SELECT u.id, u.name, min(p.period_start)::date AS first_closed,
  greatest(max(p.period_end), (SELECT max(s.period_end) FROM hrm.payroll_settlements s WHERE s.legal_entity_id = u.id))::date AS last_closed
FROM iam.org_units u LEFT JOIN hrm.payroll_periods p ON p.legal_entity_id = u.id AND p.posted_payroll_id IS NOT NULL
WHERE u.kind = 'company' GROUP BY u.id, u.name ORDER BY lower(u.name), u.id;

-- name: LegalEntityFacts :many
-- Answers to a question, the one that holds first: the latest to start, then the latest given.
SELECT f.id, f.legal_entity_id, f.value, f.from_date, f.basis, f.confirmed_at, u.name AS confirmed_by
FROM hrm.legal_entity_facts f JOIN iam.users u ON u.id = f.confirmed_by
WHERE f.key = @key ORDER BY f.legal_entity_id, f.from_date DESC, f.id DESC;

-- name: LegalEntityFactOn :one
SELECT value FROM hrm.legal_entity_facts WHERE legal_entity_id = @legal_entity_id AND key = @key AND from_date <= @on_date
ORDER BY from_date DESC, id DESC LIMIT 1;

-- name: SaveLegalEntityFact :one
INSERT INTO hrm.legal_entity_facts (legal_entity_id, key, value, from_date, basis, confirmed_by)
VALUES (@legal_entity_id, @key, @value, @from_date, @basis, @confirmed_by) RETURNING id;

-- name: LegalEntityPayrolls :many
-- The closed payrolls of a legal entity that counted its people, by month.
SELECT p.id, d.number, p.period_start, p.period_end, p.pay_date, p.headcount
FROM hrm.payroll_periods pp JOIN hrm.payrolls p ON p.id = pp.posted_payroll_id JOIN record.documents d ON d.id = p.id
WHERE pp.legal_entity_id = @legal_entity_id AND p.headcount IS NOT NULL ORDER BY p.period_start;

-- name: LegalEntityMonths :many
-- What was said of a legal entity's months, the first said first.
SELECT m.id, m.month, m.least, m.most, m.payroll_id, m.classes, m.basis, m.confirmed_at, u.name AS confirmed_by
FROM hrm.legal_entity_months m JOIN iam.users u ON u.id = m.confirmed_by
WHERE m.legal_entity_id = @legal_entity_id ORDER BY m.month, m.id;

-- name: LastPayrollMonth :one
-- The latest month a legal entity has a monthly payroll of, in whatever state.
SELECT max(p.period_start)::date FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id WHERE d.legal_entity_id = @legal_entity_id AND p.kind = 'monthly';

-- name: StateHeadcount :exec
INSERT INTO hrm.legal_entity_months (legal_entity_id, month, least, most, basis, confirmed_by)
VALUES (@legal_entity_id, @month, @least::int, @most::int, @basis, @confirmed_by);

-- name: SettleHeadcount :exec
INSERT INTO hrm.legal_entity_months (legal_entity_id, month, payroll_id, classes, basis, confirmed_by)
VALUES (@legal_entity_id, @month, @payroll_id::bigint, @classes::text, @basis, @confirmed_by);
