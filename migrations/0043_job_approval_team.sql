-- An approval step can name the team that must approve the run (upstream's
-- job.approval_team): the run page shows it and the approval check limits the
-- decision to that team's members.
ALTER TABLE job ADD COLUMN approval_team varchar(64);
