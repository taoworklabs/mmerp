-- Kinds of shift, tenant-wide. Times are wall-clock in the tenant time zone; an end not after
-- the start ends the next day. The break, when there is one, lies inside the shift.
CREATE TABLE hrm.shift_types (
    id                  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name                text NOT NULL,
    start_time          time NOT NULL,
    end_time            time NOT NULL CHECK (end_time <> start_time),
    break_start         time,
    break_minutes       smallint NOT NULL DEFAULT 0 CHECK (break_minutes >= 0),
    late_grace_minutes  smallint NOT NULL DEFAULT 0 CHECK (late_grace_minutes >= 0),
    early_grace_minutes smallint NOT NULL DEFAULT 0 CHECK (early_grace_minutes >= 0),
    active              boolean NOT NULL DEFAULT true,
    CHECK ((break_start IS NULL) = (break_minutes = 0))
);

-- The default shift (none: nothing is filled for the employee) and the ID on the time clock.
ALTER TABLE hrm.employees
    ADD COLUMN shift_type_id bigint REFERENCES hrm.shift_types,
    ADD COLUMN attendance_code text;

CREATE UNIQUE INDEX employees_attendance_code_key ON hrm.employees (attendance_code);

-- One employee, one day: the shift of that day instead of the default; null means no shift.
CREATE TABLE hrm.shift_days (
    employee_id   bigint NOT NULL REFERENCES hrm.employees,
    date          date NOT NULL,
    shift_type_id bigint REFERENCES hrm.shift_types,
    PRIMARY KEY (employee_id, date)
);

-- Clock-ins and clock-outs: the employee's own on the web, entered by HR, or from a clock's file.
CREATE TABLE hrm.punches (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id bigint NOT NULL REFERENCES hrm.employees,
    at          timestamptz NOT NULL,
    source      text NOT NULL CHECK (source IN ('web', 'manual', 'import')),
    ip          inet,
    user_agent  text,
    created_by  bigint NOT NULL REFERENCES iam.users,
    CONSTRAINT punches_employee_at_key UNIQUE (employee_id, at)
);

-- When a legal entity has rows, web clock-ins must come from one of these networks.
CREATE TABLE hrm.punch_networks (
    legal_entity_id bigint NOT NULL REFERENCES iam.org_units,
    network         cidr NOT NULL,
    PRIMARY KEY (legal_entity_id, network)
);
