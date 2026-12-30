-- name: EmployeeListBase :many
-- data:base
SELECT e.id, e.code, e.full_name, e.org_unit_id, u.name AS org_unit_name, e.email, e.phone,
       e.hire_date, e.termination_date, j.name AS job_title_name, e.job_title_id, e.manager_id
FROM hrm.employees e JOIN iam.org_units u ON u.id = e.org_unit_id
LEFT JOIN hrm.job_titles j ON j.id = e.job_title_id;

-- name: EmployeeExportBase :many
-- data:base
SELECT e.id, e.code, e.full_name, e.date_of_birth, e.gender, e.phone, e.email, e.address, e.org_unit_id, e.job_title_id, e.manager_id,
       m.code AS manager_code, e.hire_date, e.termination_date,
       e.national_id, e.social_insurance_no, e.tax_code, e.bank_account, j.name AS job_title_name,
       e.national_id_issued_on, e.national_id_issued_by, e.national_id_expires_on, e.bank_name,
       e.emergency_name, e.emergency_relation, e.emergency_phone
FROM hrm.employees e LEFT JOIN hrm.employees m ON m.id = e.manager_id
LEFT JOIN hrm.job_titles j ON j.id = e.job_title_id;

-- name: GetEmployee :one
SELECT e.*, u.name AS org_unit_name, m.code AS manager_code, m.full_name AS manager_name, a.login AS user_login,
       j.name AS job_title_name
FROM hrm.employees e
JOIN iam.org_units u ON u.id = e.org_unit_id
LEFT JOIN hrm.employees m ON m.id = e.manager_id
LEFT JOIN iam.users a ON a.id = e.user_id
LEFT JOIN hrm.job_titles j ON j.id = e.job_title_id
WHERE e.id = $1;

-- name: LockEmployee :one
-- NO KEY: serialises edits of the employee without blocking writes of rows that reference it.
SELECT * FROM hrm.employees WHERE id = $1 FOR NO KEY UPDATE;

-- name: CreateEmployee :one
INSERT INTO hrm.employees (code, full_name, date_of_birth, gender, phone, email, address, org_unit_id,
                           manager_id, user_id, hire_date, termination_date,
                           national_id, social_insurance_no, tax_code, bank_account, shift_type_id, attendance_code,
                           job_title_id, national_id_issued_on, national_id_issued_by, national_id_expires_on,
                           bank_name, emergency_name, emergency_relation, emergency_phone, previous_id, person_id, joined_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19,
        $20, $21, $22, $23, $24, $25, $26, $27, $28, $29)
RETURNING id;

-- name: UpdateEmployee :exec
UPDATE hrm.employees SET full_name = $2, date_of_birth = $3, gender = $4, phone = $5, email = $6,
    address = $7, org_unit_id = $8, manager_id = $9, user_id = $10, hire_date = $11, termination_date = $12,
    national_id = $13, social_insurance_no = $14, tax_code = $15, bank_account = $16,
    shift_type_id = $17, attendance_code = $18, job_title_id = $19,
    national_id_issued_on = $20, national_id_issued_by = $21, national_id_expires_on = $22, bank_name = $23,
    emergency_name = $24, emergency_relation = $25, emergency_phone = $26,
    version = version + 1
WHERE id = $1;

-- name: FollowingEmployee :one
-- The profile that follows this one, of the same person.
SELECT id, hire_date, org_unit_id FROM hrm.employees WHERE previous_id = $1;

-- name: ProfilesToTakeOver :many
-- Profiles hired by a date that have yet to take the account or time clock code of the one before.
SELECT e.id FROM hrm.employees e JOIN hrm.employees p ON p.id = e.previous_id
WHERE e.hire_date <= @on_date::date
  AND (e.user_id IS NULL AND p.user_id IS NOT NULL OR e.attendance_code IS NULL AND p.attendance_code IS NOT NULL)
ORDER BY e.id;

-- name: SetEmployeeIdentity :exec
UPDATE hrm.employees SET user_id = $2, attendance_code = $3, former_user_id = $4, version = version + 1 WHERE id = $1;

-- name: LockPersonProfiles :exec
-- Every profile of the people among @ids who have more than one, the newest first as edits do.
SELECT e.id FROM hrm.employees e
WHERE e.person_id IN (SELECT x.person_id FROM hrm.employees x WHERE x.id = ANY(@ids::bigint[]))
  AND EXISTS (SELECT 1 FROM hrm.employees n WHERE n.person_id = e.person_id AND n.id <> e.id)
ORDER BY e.id DESC FOR NO KEY UPDATE OF e;

-- name: NewPerson :one
INSERT INTO hrm.persons DEFAULT VALUES RETURNING id;

-- name: DeletePerson :exec
DELETE FROM hrm.persons WHERE id = $1;

-- name: LockPeople :exec
-- Every profile of the people @ids are, the newest first as edits do.
SELECT e.id FROM hrm.employees e
WHERE e.person_id IN (SELECT x.person_id FROM hrm.employees x WHERE x.id = ANY(@ids::bigint[]))
ORDER BY e.id DESC FOR NO KEY UPDATE OF e;

-- name: PersonProfiles :many
-- Every profile of the person an employee is, in the order they were hired.
SELECT e.id, e.code, e.full_name, e.org_unit_id, u.name AS org_unit_name, e.hire_date, e.termination_date, e.previous_id, e.person_id, e.joined_at, e.user_id,
       e.national_id, e.social_insurance_no, e.tax_code
FROM hrm.employees me JOIN hrm.employees e ON e.person_id = me.person_id JOIN iam.org_units u ON u.id = e.org_unit_id
WHERE me.id = $1 ORDER BY e.hire_date, e.id;

-- name: ProfilesOfPerson :many
SELECT id, org_unit_id, hire_date, termination_date FROM hrm.employees WHERE person_id = $1 ORDER BY id;

-- name: SetPerson :exec
UPDATE hrm.employees SET person_id = @person_id, joined_at = sqlc.narg(joined_at), version = version + 1 WHERE id = @id;

-- name: NationalIDs :many
-- Everyone with a national ID, or only those under a posted contract at some time of a period.
SELECT e.id, e.code, e.person_id, e.national_id FROM hrm.employees e
WHERE e.national_id IS NOT NULL AND (sqlc.narg(period_start)::date IS NULL OR EXISTS (
    SELECT 1 FROM hrm.contracts c JOIN record.documents d ON d.id = c.id
    WHERE c.employee_id = e.id AND c.parent_id IS NULL AND d.status = 'posted'
      AND c.start_date <= sqlc.narg(period_end)::date AND (c.end_date IS NULL OR c.end_date >= sqlc.narg(period_start))
      AND e.hire_date <= sqlc.narg(period_end) AND (e.termination_date IS NULL OR e.termination_date >= sqlc.narg(period_start))))
ORDER BY e.id;

-- name: PaidSince :many
-- The legal entities with a closed payroll that has a line of the profiles computed since an instant.
SELECT DISTINCT d.legal_entity_id::bigint AS legal_entity_id FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id
WHERE d.status = 'posted' AND p.computed_at >= @since AND EXISTS (SELECT 1 FROM hrm.payroll_lines l WHERE l.payroll_id = p.id AND l.employee_id = ANY(@ids::bigint[]))
ORDER BY 1;

-- name: ClosedLinesPaid :many
-- The lines of the profiles on closed payrolls paid in a stretch of days.
SELECT p.id, d.number, d.legal_entity_id::bigint AS legal_entity_id, l.employee_id, l.data FROM hrm.payrolls p JOIN record.documents d ON d.id = p.id JOIN hrm.payroll_lines l ON l.payroll_id = p.id
WHERE d.status = 'posted' AND p.pay_date BETWEEN @from_date AND @to_date AND l.employee_id = ANY(@ids::bigint[]) ORDER BY p.id, l.employee_id;

-- name: EmployeeCodeTaken :one
SELECT EXISTS (SELECT 1 FROM hrm.employees WHERE lower(code) = lower($1));

-- name: IsManager :one
-- Whether the user is linked to an employee above @employee on its manager chain.
WITH RECURSIVE up AS (
    SELECT e.manager_id AS id FROM hrm.employees e WHERE e.id = @employee::bigint
    UNION
    SELECT e.manager_id FROM hrm.employees e JOIN up ON e.id = up.id
)
SELECT EXISTS (SELECT 1 FROM up JOIN hrm.employees m ON m.id = up.id WHERE m.user_id = @actor::bigint);

-- name: ManagerUser :one
-- The account of the manager @level steps above @employee.
WITH RECURSIVE chain (id, depth) AS (
    SELECT e.manager_id, 1 FROM hrm.employees e WHERE e.id = @employee::bigint
    UNION ALL
    SELECT e.manager_id, chain.depth + 1 FROM hrm.employees e JOIN chain ON e.id = chain.id WHERE chain.depth < @level::int
)
SELECT m.user_id FROM chain JOIN hrm.employees m ON m.id = chain.id WHERE chain.depth = @level::int;

-- name: EmployeesByUser :many
-- The profiles of an account: one, or each job of the person.
SELECT e.id, e.code, e.full_name, e.org_unit_id, u.name AS org_unit_name, e.termination_date
FROM hrm.employees e JOIN iam.org_units u ON u.id = e.org_unit_id WHERE e.user_id = $1 ORDER BY e.hire_date, e.id;

-- name: LockAccount :exec
SELECT pg_advisory_xact_lock(hashtextextended('hrm.account', @user_id::bigint));

-- name: AccountOfAnother :one
SELECT EXISTS (SELECT 1 FROM hrm.employees WHERE user_id = @user_id::bigint AND person_id <> @person_id::bigint);

-- name: HasReports :one
SELECT EXISTS (SELECT 1 FROM hrm.employees e JOIN hrm.employees m ON m.id = e.manager_id WHERE m.user_id = @user_id::bigint);

-- name: EmployeesByCodes :many
SELECT id, code, org_unit_id FROM hrm.employees WHERE lower(code) = ANY(@codes::text[]);

-- name: AnyEmployee :one
SELECT EXISTS (SELECT 1 FROM hrm.employees);

-- name: EmployeeUnits :many
SELECT id, org_unit_id FROM hrm.employees WHERE id = ANY(@ids::bigint[]);
