-- Where an employee worked, as what and under whom, over time. An employee always has one row
-- with a null from_date, in force since they were hired; each later row takes over on its
-- from_date. The latest row in force is what hrm.employees holds.
CREATE TABLE hrm.work_history (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id  bigint NOT NULL REFERENCES hrm.employees,
    from_date    date,
    org_unit_id  bigint NOT NULL REFERENCES iam.org_units,
    job_title_id bigint REFERENCES hrm.job_titles,
    manager_id   bigint REFERENCES hrm.employees,
    UNIQUE NULLS NOT DISTINCT (employee_id, from_date)
);

INSERT INTO hrm.work_history (employee_id, org_unit_id, job_title_id, manager_id)
SELECT id, org_unit_id, job_title_id, manager_id FROM hrm.employees;
