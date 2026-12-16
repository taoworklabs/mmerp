-- Bumped by every write of the item; an edit made on an older version is refused,
-- so two people editing the same item never overwrite each other unseen.
ALTER TABLE item.items ADD COLUMN version int NOT NULL DEFAULT 1;
