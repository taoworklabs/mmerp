-- What HR keeps beside the encrypted numbers: when, where and until when the ID was issued, the
-- account's bank, and who to call in an emergency.
ALTER TABLE hrm.employees
    ADD COLUMN national_id_issued_on date,
    ADD COLUMN national_id_issued_by text,
    ADD COLUMN national_id_expires_on date,
    ADD COLUMN bank_name text,
    ADD COLUMN emergency_name text,
    ADD COLUMN emergency_relation text,
    ADD COLUMN emergency_phone text;
