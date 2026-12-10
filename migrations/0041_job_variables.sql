-- Upstream's 2.34 job variables: a run can carry variables that override the
-- workspace's for that run only. The values are stored as one encrypted JSON
-- map, the names separately so the run details can list them without the
-- values, and variables_as_arguments marks the Terraform CLI runs whose values
-- are HCL literals to pass as --var rather than TF_VAR_ environment entries.
ALTER TABLE job ADD COLUMN encrypted_variables text;
ALTER TABLE job ADD COLUMN variable_names text;
ALTER TABLE job ADD COLUMN variables_as_arguments boolean NOT NULL DEFAULT false;
