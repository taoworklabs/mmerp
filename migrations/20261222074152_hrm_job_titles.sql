-- Job titles, entered by the customer: what an employee's position is called.
CREATE TABLE hrm.job_titles (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name   text NOT NULL,
    active boolean NOT NULL DEFAULT true
);

CREATE UNIQUE INDEX job_titles_name_key ON hrm.job_titles (lower(name));

ALTER TABLE hrm.employees ADD COLUMN job_title_id bigint REFERENCES hrm.job_titles;
