-- name: StartWorkHistory :exec
INSERT INTO hrm.work_history (employee_id, org_unit_id, job_title_id, manager_id) VALUES ($1, $2, $3, $4);

-- name: LastWorkEntry :one
SELECT * FROM hrm.work_history WHERE employee_id = $1 ORDER BY from_date DESC NULLS LAST LIMIT 1;

-- name: AddWorkEntry :exec
INSERT INTO hrm.work_history (employee_id, from_date, org_unit_id, job_title_id, manager_id, document_id) VALUES ($1, $2, $3, $4, $5, $6);

-- name: RewriteWorkEntry :exec
UPDATE hrm.work_history SET org_unit_id = $2, job_title_id = $3, manager_id = $4, document_id = $5 WHERE id = $1;

-- name: DeleteWorkEntry :exec
DELETE FROM hrm.work_history WHERE id = $1;

-- name: FirstMove :one
-- The date of the employee's first entry after the one from hiring; null without one.
SELECT min(from_date)::date AS from_date FROM hrm.work_history WHERE employee_id = $1;

-- name: MovesAfter :many
-- Every date after @after on which someone's place changes.
SELECT DISTINCT from_date FROM hrm.work_history WHERE from_date > @after::date ORDER BY from_date;

-- name: ManagersOn :many
-- The employee and everyone above it on a date; UNION stops on a cycle.
WITH RECURSIVE chain (employee_id) AS (
    SELECT @start::bigint
    UNION
    SELECT w.manager_id FROM chain JOIN LATERAL (
        SELECT h.manager_id FROM hrm.work_history h
        WHERE h.employee_id = chain.employee_id AND (h.from_date IS NULL OR h.from_date <= @on_date::date)
        ORDER BY h.from_date DESC NULLS LAST LIMIT 1
    ) w ON w.manager_id IS NOT NULL
)
SELECT employee_id::bigint AS employee_id FROM chain;

-- name: LockManagerTree :exec
-- Serialises manager changes so two concurrent transfers cannot close a cycle.
SELECT pg_advisory_xact_lock(hashtext('hrm.manager_tree'));

-- name: PlaceOn :one
SELECT org_unit_id, job_title_id, manager_id FROM hrm.work_history
WHERE employee_id = @employee_id AND (from_date IS NULL OR from_date <= @on_date::date)
ORDER BY from_date DESC NULLS LAST LIMIT 1;

-- name: EmployeesToPlace :many
-- Employees whose profile is not the place their work history gives on a date.
SELECT e.id FROM hrm.employees e
JOIN LATERAL (
    SELECT h.org_unit_id, h.job_title_id, h.manager_id FROM hrm.work_history h
    WHERE h.employee_id = e.id AND (h.from_date IS NULL OR h.from_date <= @on_date::date)
    ORDER BY h.from_date DESC NULLS LAST LIMIT 1
) w ON true
WHERE w.org_unit_id <> e.org_unit_id OR w.job_title_id IS DISTINCT FROM e.job_title_id OR w.manager_id IS DISTINCT FROM e.manager_id
ORDER BY e.id;

-- name: PlaceEmployee :exec
UPDATE hrm.employees SET org_unit_id = @org_unit_id, job_title_id = @job_title_id, manager_id = @manager_id, version = version + 1 WHERE id = @id;

-- name: WorkHistory :many
SELECT h.id, coalesce(h.from_date, e.hire_date)::date AS from_date,
       coalesce(lead(h.from_date) OVER (ORDER BY h.from_date NULLS FIRST) - 1, e.termination_date)::date AS to_date,
       h.org_unit_id, u.name AS org_unit_name, h.job_title_id, j.name AS job_title_name,
       h.manager_id, m.code AS manager_code, m.full_name AS manager_name, h.document_id, d.number AS document_number
FROM hrm.work_history h
JOIN hrm.employees e ON e.id = h.employee_id
JOIN iam.org_units u ON u.id = h.org_unit_id
LEFT JOIN hrm.job_titles j ON j.id = h.job_title_id
LEFT JOIN hrm.employees m ON m.id = h.manager_id
LEFT JOIN record.documents d ON d.id = h.document_id
WHERE h.employee_id = $1
ORDER BY h.from_date DESC NULLS LAST;

-- name: JobTitlesOn :many
SELECT DISTINCT ON (h.employee_id) h.employee_id, j.name
FROM hrm.work_history h LEFT JOIN hrm.job_titles j ON j.id = h.job_title_id
WHERE h.employee_id = ANY(@ids::bigint[]) AND (h.from_date IS NULL OR h.from_date <= @on_date::date)
ORDER BY h.employee_id, h.from_date DESC NULLS LAST;
