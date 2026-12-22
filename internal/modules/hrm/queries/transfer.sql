-- name: GetTransfer :one
SELECT t.*, d.date AS effective_date, d.org_unit_id AS filed_org_unit_id,
       e.code AS employee_code, e.full_name AS employee_name, e.user_id AS employee_user_id,
       u.name AS org_unit_name, j.name AS job_title_name, m.code AS manager_code, m.full_name AS manager_name,
       pu.name AS previous_org_unit_name, pj.name AS previous_job_title_name, pm.code AS previous_manager_code, pm.full_name AS previous_manager_name
FROM hrm.transfers t
JOIN record.documents d ON d.id = t.id
JOIN hrm.employees e ON e.id = t.employee_id
JOIN iam.org_units u ON u.id = t.org_unit_id
LEFT JOIN hrm.job_titles j ON j.id = t.job_title_id
LEFT JOIN hrm.employees m ON m.id = t.manager_id
JOIN iam.org_units pu ON pu.id = t.previous_org_unit_id
LEFT JOIN hrm.job_titles pj ON pj.id = t.previous_job_title_id
LEFT JOIN hrm.employees pm ON pm.id = t.previous_manager_id
WHERE t.id = $1;

-- name: CreateTransfer :exec
INSERT INTO hrm.transfers (id, employee_id, org_unit_id, job_title_id, manager_id, reason,
                           previous_org_unit_id, previous_job_title_id, previous_manager_id, previous_document_id)
VALUES (@id, @employee_id, @org_unit_id, @job_title_id, @manager_id, @reason,
        @previous_org_unit_id, @previous_job_title_id, @previous_manager_id, @previous_document_id);

-- name: UpdateTransfer :exec
UPDATE hrm.transfers SET org_unit_id = @org_unit_id, job_title_id = @job_title_id, manager_id = @manager_id, reason = @reason
WHERE id = @id;

-- name: SetTransferPrevious :exec
UPDATE hrm.transfers SET previous_org_unit_id = @previous_org_unit_id, previous_job_title_id = @previous_job_title_id,
    previous_manager_id = @previous_manager_id, previous_document_id = @previous_document_id
WHERE id = @id;

-- name: DeleteTransfer :exec
DELETE FROM hrm.transfers WHERE id = $1;

-- name: OpenTransferOf :one
-- Another transfer of the employee not yet posted.
SELECT d.id, d.number FROM hrm.transfers t JOIN record.documents d ON d.id = t.id
WHERE t.employee_id = @employee_id AND t.id <> @except_id AND d.status IN ('draft', 'pending_approval')
ORDER BY d.id LIMIT 1;

-- name: TransferListBase :many
-- data:base
SELECT t.id, d.number, d.status, d.org_unit_id, d.date, t.employee_id, e.code AS employee_code, e.full_name AS employee_name,
       u.name AS org_unit_name, j.name AS job_title_name, pu.name AS previous_org_unit_name, pj.name AS previous_job_title_name
FROM hrm.transfers t
JOIN record.documents d ON d.id = t.id
JOIN hrm.employees e ON e.id = t.employee_id
JOIN iam.org_units u ON u.id = t.org_unit_id
LEFT JOIN hrm.job_titles j ON j.id = t.job_title_id
JOIN iam.org_units pu ON pu.id = t.previous_org_unit_id
LEFT JOIN hrm.job_titles pj ON pj.id = t.previous_job_title_id;
