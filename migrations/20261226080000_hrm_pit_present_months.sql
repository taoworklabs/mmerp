-- A foreigner in Vietnam for part of the year has the personal deduction for those months only;
-- null is the whole year's.
ALTER TABLE hrm.pit_authorisations ADD COLUMN present_months int CHECK (present_months BETWEEN 1 AND 11);
