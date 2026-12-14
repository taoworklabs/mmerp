-- Bumped by every write of the partner's identity; an edit made on an older version is refused,
-- so two users saving the same partner cannot overwrite each other unseen.
ALTER TABLE partner.partners ADD COLUMN version int NOT NULL DEFAULT 1;
