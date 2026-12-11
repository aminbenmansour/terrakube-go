-- The bundle a plan step stored for its apply step, and its sha256
-- (upstream's job.terraform_plan_artifacts and
-- job.terraform_plan_artifacts_checksum). The executor writes the location
-- after a plan with changes and clears it once the bundle is restored or the
-- run ends; users never set it.
ALTER TABLE job ADD COLUMN terraform_plan_artifacts text;
ALTER TABLE job ADD COLUMN terraform_plan_artifacts_checksum text;
