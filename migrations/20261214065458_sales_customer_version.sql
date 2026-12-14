-- Bumped by every write of the customer role; the identity has the partner's own version.
ALTER TABLE sales.customers ADD COLUMN version int NOT NULL DEFAULT 1;
