-- The person above their profiles: one profile is one employment with one legal entity. Only an
-- identity; what is known of someone stays on each profile.
CREATE TABLE hrm.persons (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY
);

-- joined_at is when the profile was put beside others of the same person: payrolls computed since
-- may stand on it.
ALTER TABLE hrm.employees
    ADD COLUMN person_id bigint REFERENCES hrm.persons,
    ADD COLUMN joined_at timestamptz;

-- Whoever was hired again is one person, numbered as their first profile: closed payrolls keep
-- what they added up under that number.
WITH RECURSIVE own (root, id) AS (
    SELECT e.id, e.id FROM hrm.employees e WHERE e.previous_id IS NULL
    UNION ALL
    SELECT o.root, e.id FROM own o JOIN hrm.employees e ON e.previous_id = o.id
), made AS (
    INSERT INTO hrm.persons (id) OVERRIDING SYSTEM VALUE SELECT DISTINCT root FROM own RETURNING id
)
UPDATE hrm.employees e SET person_id = own.root FROM own JOIN made ON made.id = own.root WHERE e.id = own.id;

SELECT setval(pg_get_serial_sequence('hrm.persons', 'id'), (SELECT max(id) FROM hrm.persons)) WHERE EXISTS (SELECT 1 FROM hrm.persons);

ALTER TABLE hrm.employees ALTER COLUMN person_id SET NOT NULL;
CREATE INDEX employees_person_id_idx ON hrm.employees (person_id);

-- One account sees every job of its person. That it is of no one else is checked under a lock.
ALTER TABLE hrm.employees DROP CONSTRAINT employees_user_id_key;
CREATE INDEX employees_user_id_idx ON hrm.employees (user_id);
