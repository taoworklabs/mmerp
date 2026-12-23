-- The account that held this profile until it moved to the profile that follows, so its owner
-- still reads the payslips of this one.
ALTER TABLE hrm.employees ADD COLUMN former_user_id bigint REFERENCES iam.users;
