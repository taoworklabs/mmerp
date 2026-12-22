-- name: ListJobTitles :many
SELECT * FROM hrm.job_titles ORDER BY lower(name);

-- name: GetJobTitle :one
SELECT * FROM hrm.job_titles WHERE id = $1;

-- name: CreateJobTitle :one
INSERT INTO hrm.job_titles (name, active) VALUES ($1, $2) RETURNING id;

-- name: UpdateJobTitle :execrows
UPDATE hrm.job_titles SET name = $2, active = $3 WHERE id = $1;
