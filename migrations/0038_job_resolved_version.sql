-- The executor reports the concrete Terraform/OpenTofu version it resolved
-- from the workspace constraint. Later steps of the job reuse it, because a
-- saved plan can only be read by the version that created it.
ALTER TABLE job ADD COLUMN resolved_terraform_version varchar(64);
