-- A tenant-wide table: prose about the tenant, timestamps or a float never trips the check.
CREATE TABLE hrm.ok (
  id bigint PRIMARY KEY,
  amount bigint NOT NULL,
  rate numeric(9, 6) NOT NULL,
  work_date date NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamp with time zone,
  note text NOT NULL DEFAULT 'real tenant timestamp'
);
