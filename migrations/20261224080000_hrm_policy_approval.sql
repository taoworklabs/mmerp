-- A change to a statutory value is proposed by one person and takes effect once another has
-- approved it. It is never edited: another value is another row, and going back to the
-- bundle's value is a row without content.
ALTER TABLE hrm.policy_changes RENAME COLUMN changed_by TO created_by;
ALTER TABLE hrm.policy_changes RENAME COLUMN changed_at TO created_at;
ALTER TABLE hrm.policy_changes
    ALTER COLUMN content DROP NOT NULL,
    -- Why it differs from the bundle; null for values saved before approvals existed.
    ADD COLUMN kind text CHECK (kind IN ('statutory_update', 'bundle_correction', 'return')),
    -- replaced: was in force until another change of the same value and date was approved.
    ADD COLUMN status text NOT NULL DEFAULT 'approved' CHECK (status IN ('pending', 'approved', 'rejected', 'replaced')),
    ADD COLUMN document text,
    ADD COLUMN promulgated_on date,
    ADD COLUMN note text,
    ADD COLUMN decided_by bigint REFERENCES iam.users,
    ADD COLUMN decided_at timestamptz,
    ADD COLUMN decision_note text,
    -- Payrolls may be sent without waiting for a pending change through this day.
    ADD COLUMN deferred_until date,
    ADD COLUMN defer_reason text,
    ADD CONSTRAINT policy_changes_return_check CHECK ((content IS NULL) = (kind IS NOT DISTINCT FROM 'return')),
    ADD CONSTRAINT policy_changes_two_people_check CHECK (decided_by <> created_by),
    ADD CONSTRAINT policy_changes_saved_check CHECK (kind IS NOT NULL OR status IN ('approved', 'replaced')),
    ADD CONSTRAINT policy_changes_defer_check CHECK ((deferred_until IS NULL) = (defer_reason IS NULL)),
    DROP CONSTRAINT policy_changes_object_id_jurisdiction_effective_from_key;
ALTER TABLE hrm.policy_changes ALTER COLUMN status DROP DEFAULT;

CREATE UNIQUE INDEX policy_changes_approved_key ON hrm.policy_changes (object_id, jurisdiction, effective_from) WHERE status = 'approved';
CREATE UNIQUE INDEX policy_changes_pending_key ON hrm.policy_changes (object_id, jurisdiction, effective_from) WHERE status = 'pending';

-- What was decided about each bundle, never edited: the one approved last is in force. A new
-- version of the app brings a bundle; it changes nothing until someone approves it.
CREATE TABLE hrm.policy_reviews (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    bundle_id  bigint NOT NULL REFERENCES hrm.policy_bundles,
    decision   text NOT NULL CHECK (decision IN ('approved', 'deferred')),
    until      date,
    reason     text,
    -- Null: the first bundle of an installation, which had none to compare with.
    decided_by bigint REFERENCES iam.users,
    decided_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((decision = 'deferred') = (until IS NOT NULL)),
    CHECK (decision <> 'deferred' OR reason IS NOT NULL)
);

INSERT INTO hrm.policy_reviews (bundle_id, decision) SELECT max(id), 'approved' FROM hrm.policy_bundles HAVING count(*) > 0;
