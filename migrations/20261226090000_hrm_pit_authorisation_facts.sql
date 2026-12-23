-- What an authorisation rests on that mmerp cannot see: the day the year is finalised, the income
-- the person declared from elsewhere, the month a foreigner first came to Vietnam in the year,
-- and why HR took one the contracts do not settle. Rows from before have none, and the yearly
-- reports refuse them until someone looks.
ALTER TABLE hrm.pit_authorisations
    ADD COLUMN finalised_on   date,
    ADD COLUMN other_income   text CHECK (other_income IN ('none', 'withheld_10')),
    ADD COLUMN arrived_month  int CHECK (arrived_month BETWEEN 2 AND 12),
    ADD COLUMN review_reasons text[] NOT NULL DEFAULT '{}',
    ADD COLUMN review_note    text,
    ADD CONSTRAINT pit_authorisations_facts CHECK ((finalised_on IS NULL) = (other_income IS NULL)),
    ADD CONSTRAINT pit_authorisations_after_year CHECK (finalised_on > make_date(year, 12, 31)),
    ADD CONSTRAINT pit_authorisations_reviewed CHECK (cardinality(review_reasons) = 0 OR review_note <> '');
