-- Upstream publishes a finished webhook-triggered run's state to the VCS.
-- The timestamp records the one attempt, so replicas never both post and a
-- retry is never repeated; upstream does not retry either.
ALTER TABLE job ADD COLUMN commit_status_date timestamptz;
