-- Bumped by every write of the supplier role; the identity has the partner's own version.
ALTER TABLE purchase.suppliers ADD COLUMN version int NOT NULL DEFAULT 1;
