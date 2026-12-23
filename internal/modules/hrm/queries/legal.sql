-- name: PolicyChanges :many
SELECT id, object_id, jurisdiction, effective_from, content, origin, changed_by FROM hrm.policy_changes
ORDER BY object_id, jurisdiction, effective_from;

-- name: SavePolicyChange :exec
INSERT INTO hrm.policy_changes (object_id, jurisdiction, effective_from, content, origin, changed_by)
VALUES (@object_id, @jurisdiction, @effective_from, @content, 'user', @changed_by)
ON CONFLICT (object_id, jurisdiction, effective_from)
DO UPDATE SET content = excluded.content, origin = excluded.origin, changed_by = excluded.changed_by, changed_at = now();

-- name: InstallPolicyBundle :exec
INSERT INTO hrm.policy_bundles (publisher, country, revision, digest, content)
VALUES (@publisher, @country, @revision, @digest, @content) ON CONFLICT DO NOTHING;

-- name: LegalEntities :many
SELECT id FROM iam.org_units WHERE kind = 'company' ORDER BY id;
