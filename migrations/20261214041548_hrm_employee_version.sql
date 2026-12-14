-- Bumped by every write of the employee; an edit made on an older version is refused, so two
-- cards, tabs or users saving the same employee cannot overwrite each other unseen.
ALTER TABLE hrm.employees ADD COLUMN version int NOT NULL DEFAULT 1;
