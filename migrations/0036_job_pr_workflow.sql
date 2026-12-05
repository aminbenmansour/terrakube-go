-- PR workflow columns from upstream 2.31 and 2.33. A pull-request run records
-- the PR it belongs to and the result comment posted for it; an apply comment
-- run also records the comment that commanded it. pr_comment_error is the last
-- failure, kept so the UI can explain why no result appeared.
ALTER TABLE job ADD COLUMN pr_number integer;
ALTER TABLE job ADD COLUMN pr_comment_id varchar(64);
ALTER TABLE job ADD COLUMN command_comment_id varchar(64);
ALTER TABLE job ADD COLUMN pr_apply_enabled boolean NOT NULL DEFAULT false;
ALTER TABLE job ADD COLUMN pr_comment_error varchar(1024);

-- The result-comment dispatcher scans terminal PR runs that have no comment
-- yet (or hold a stale claim); the partial index keeps that scan small and
-- still allows the ordered scan by id.
CREATE INDEX job_pr_comment_pending_idx ON job (id)
    WHERE pr_number IS NOT NULL
      AND (pr_comment_id IS NULL OR pr_comment_id = 'posting');
