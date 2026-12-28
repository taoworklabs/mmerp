-- A separate payroll pays only what is entered on it, on a day of its own, beside the monthly payroll
-- of the period: it holds no period, and its period is the month it is paid in.
ALTER TABLE hrm.payrolls ADD COLUMN kind text NOT NULL DEFAULT 'monthly' CHECK (kind IN ('monthly', 'separate'));
ALTER TABLE hrm.payrolls ADD CONSTRAINT payrolls_separate_period_check CHECK (kind = 'monthly' OR pay_date BETWEEN period_start AND period_end);
