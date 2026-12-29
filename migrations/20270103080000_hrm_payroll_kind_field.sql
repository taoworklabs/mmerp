-- Approval rules may ask the kind of a payroll, which each document carries from now on: also those
-- drawn up before, or a rule would take them for a kind nobody knows.
UPDATE record.documents d SET fields = d.fields || jsonb_build_object('kind', p.kind)
FROM hrm.payrolls p WHERE p.id = d.id AND d.doc_type = 'hrm.payroll';
