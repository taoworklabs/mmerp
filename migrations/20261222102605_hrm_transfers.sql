-- A transfer is a document (see hrm.leave_requests for the deferred FK); its date is the first
-- day in the new place. It holds the whole new place, changed or not; previous_* is the place it
-- replaces, taken again on posting and restored on cancelling.
CREATE TABLE hrm.transfers (
    id                    bigint PRIMARY KEY REFERENCES record.documents DEFERRABLE INITIALLY DEFERRED,
    employee_id           bigint NOT NULL REFERENCES hrm.employees,
    org_unit_id           bigint NOT NULL REFERENCES iam.org_units,
    job_title_id          bigint REFERENCES hrm.job_titles,
    manager_id            bigint REFERENCES hrm.employees,
    reason                text,
    previous_org_unit_id  bigint NOT NULL REFERENCES iam.org_units,
    previous_job_title_id bigint REFERENCES hrm.job_titles,
    previous_manager_id   bigint REFERENCES hrm.employees,
    previous_document_id  bigint REFERENCES hrm.transfers
);

CREATE INDEX transfers_employee_id_idx ON hrm.transfers (employee_id);

-- The transfer an entry comes from; null for the one made with the employee.
ALTER TABLE hrm.work_history ADD COLUMN document_id bigint REFERENCES hrm.transfers;
