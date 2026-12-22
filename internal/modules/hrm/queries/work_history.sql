-- name: StartWorkHistory :exec
INSERT INTO hrm.work_history (employee_id, org_unit_id, job_title_id, manager_id) VALUES ($1, $2, $3, $4);

-- name: CorrectWorkHistory :exec
-- Rewrites the employee's latest row; max ignores the null of the first one.
UPDATE hrm.work_history h SET org_unit_id = $2, job_title_id = $3, manager_id = $4
WHERE h.employee_id = $1
  AND h.from_date IS NOT DISTINCT FROM (SELECT max(l.from_date) FROM hrm.work_history l WHERE l.employee_id = $1);

-- name: WorkHistory :many
SELECT h.id, coalesce(h.from_date, e.hire_date)::date AS from_date,
       coalesce(lead(h.from_date) OVER (ORDER BY h.from_date NULLS FIRST) - 1, e.termination_date)::date AS to_date,
       u.name AS org_unit_name, j.name AS job_title_name, m.code AS manager_code, m.full_name AS manager_name
FROM hrm.work_history h
JOIN hrm.employees e ON e.id = h.employee_id
JOIN iam.org_units u ON u.id = h.org_unit_id
LEFT JOIN hrm.job_titles j ON j.id = h.job_title_id
LEFT JOIN hrm.employees m ON m.id = h.manager_id
WHERE h.employee_id = $1
ORDER BY h.from_date DESC NULLS LAST;

-- name: JobTitlesOn :many
SELECT DISTINCT ON (h.employee_id) h.employee_id, j.name
FROM hrm.work_history h LEFT JOIN hrm.job_titles j ON j.id = h.job_title_id
WHERE h.employee_id = ANY(@ids::bigint[]) AND (h.from_date IS NULL OR h.from_date <= @on_date::date)
ORDER BY h.employee_id, h.from_date DESC NULLS LAST;
