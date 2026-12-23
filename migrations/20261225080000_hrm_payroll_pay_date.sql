-- The day a payroll's pay is handed over: income tax is recognised and reported by it. Payrolls
-- from before it was asked for were taxed and reported in their own month, and stay there.
ALTER TABLE hrm.payrolls ADD COLUMN pay_date date CHECK (pay_date >= period_start);
UPDATE hrm.payrolls SET pay_date = period_end;
ALTER TABLE hrm.payrolls ALTER COLUMN pay_date SET NOT NULL;
