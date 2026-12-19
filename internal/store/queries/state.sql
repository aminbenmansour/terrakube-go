-- name: GetJob :one
SELECT * FROM job WHERE id = $1;

-- name: ListJobsByOrganization :many
SELECT * FROM job
WHERE organization_id = $1 AND deleted = false
ORDER BY id DESC;

-- name: LockJobForUpdate :one
-- Row-locks an active run for reconciliation, matching upstream's
-- JobRepository.lockForUpdate. A deleted run is invisible to the deriver.
SELECT * FROM job
WHERE id = $1 AND deleted = false
FOR UPDATE;

-- name: ListJobsForReconciliation :many
-- Active runs a reconciliation report considers, in id order.
SELECT * FROM job
WHERE deleted = false
  AND status IN ('pending', 'approved', 'waitingApproval', 'queue', 'running')
ORDER BY id ASC;

-- name: ListJobsByWorkspace :many
SELECT * FROM job
WHERE workspace_id = $1 AND deleted = false
ORDER BY id DESC;

-- name: CountJobsByStatus :many
SELECT status, count(*) AS total
FROM job
WHERE deleted = false
GROUP BY status;

-- name: GetStep :one
SELECT * FROM step WHERE id = $1;

-- name: GetHistory :one
SELECT * FROM history WHERE id = $1;

-- name: GetLatestHistory :one
SELECT * FROM history
WHERE workspace_id = $1
ORDER BY created_date DESC, id DESC
LIMIT 1;

-- name: ListHistoryByWorkspace :many
SELECT * FROM history
WHERE workspace_id = $1
ORDER BY created_date DESC, id DESC;

-- name: GetHistoryByJobReference :one
SELECT * FROM history
WHERE workspace_id = $1 AND job_reference = $2
ORDER BY created_date DESC, id DESC
LIMIT 1;

-- name: GetHistoryBefore :one
SELECT * FROM history
WHERE workspace_id = $1 AND created_date < $2
ORDER BY created_date DESC, id DESC
LIMIT 1;

-- name: CreateHistory :one
INSERT INTO history (id, workspace_id, job_reference, output, serial, md5, lineage, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: CreateJob :one
INSERT INTO job (organization_id, workspace_id, command, status, output, via, auto_apply, refresh, plan_changes, created_by, tcl, template_reference,
                 triggered_by_job_id, cascade_depth, commit_id, override_branch)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
RETURNING *;

-- name: SetJobVariables :one
UPDATE job
SET encrypted_variables = $2, variable_names = $3, variables_as_arguments = $4
WHERE id = $1
RETURNING *;

-- name: GetJobByWorkspaceAndTrigger :one
SELECT * FROM job
WHERE workspace_id = $1 AND triggered_by_job_id = $2
ORDER BY id DESC
LIMIT 1;

-- name: DeleteJob :exec
-- Only for a just-created dependent whose steps could not all be written; a
-- normal job is soft-deleted so its history stays visible.
DELETE FROM job WHERE id = $1;

-- name: CreateStep :one
INSERT INTO step (id, job_id, step_number, name, status, log_status, output)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateJobStatus :one
-- Completing a job and recording its dispatch work are one statement, so a
-- crash between them cannot lose either. The run trigger event is only written
-- for a completed job with an enabled edge to a live destination; the unique
-- job_id makes a repeated completion a no-op.
--
-- A notification row is written for every active configuration in scope (the
-- workspace's own, or an organization-wide one) whose trigger names the new
-- status and whose template filter matches. The payload is rendered at
-- dispatch time, so the row carries only the status it was written for. A
-- "failed" row is held for a short grace period: a lost API-to-executor
-- response flips the job to failed briefly before the executor's own callback
-- corrects it, and the dispatcher drops the row if the live status moved on.
--
-- A cancelled job stays cancelled: the update matches no row, and the final
-- SELECT returns nothing, so a caller that had already loaded the job cannot
-- write its stale status over a cancel committed while it was dispatching.
WITH updated AS (
    UPDATE job
    SET status = $2,
        updated_date = now()
    WHERE job.id = $1
      AND (LOWER(job.status) NOT IN ('cancelled', 'canceled')
           OR LOWER($2) IN ('cancelled', 'canceled'))
    RETURNING job.id, job.workspace_id, job.status
), event AS (
    INSERT INTO run_trigger_event (id, job_id, status)
    SELECT gen_random_uuid()::text, updated.id, 'PENDING'
    FROM updated
    WHERE updated.status = 'completed'
      AND EXISTS (
          SELECT 1
          FROM workspace_run_trigger t
          JOIN workspace w ON w.id = t.destination_workspace_id
          WHERE t.source_workspace_id = updated.workspace_id
            AND t.enabled
            AND w.deleted = false
      )
    ON CONFLICT (job_id) DO NOTHING
    RETURNING job_id
), notification AS (
    INSERT INTO notification_outbox (id, job_id, configuration_id, status, job_status, next_attempt_at)
    SELECT gen_random_uuid()::text, updated.id, c.id, 'PENDING', updated.status,
           CASE
               WHEN updated.status = 'failed' THEN now() + make_interval(secs => 90)
           END
    FROM updated
    JOIN job j ON j.id = updated.id
    JOIN workspace w ON w.id = j.workspace_id
    JOIN notification_configuration c
      ON c.active
     AND (c.workspace_id = w.id
          OR (c.workspace_id IS NULL AND c.organization_id = w.organization_id))
    JOIN notification_trigger t
      ON t.configuration_id = c.id
     AND t.job_status = updated.status
    WHERE NOT EXISTS (
              SELECT 1 FROM notification_configuration_template ct
              WHERE ct.configuration_id = c.id
          )
       OR EXISTS (
              SELECT 1 FROM notification_configuration_template ct
              WHERE ct.configuration_id = c.id
                AND ct.template_id = j.template_reference
          )
    ON CONFLICT DO NOTHING
    RETURNING id
)
SELECT * FROM job WHERE job.id = $1 AND EXISTS (SELECT 1 FROM updated);

-- name: SetJobApprovalTeam :exec
-- The team an approval step names is recorded when the run parks there, so the
-- run page and the approval check can restrict the decision to its members.
UPDATE job
SET approval_team = $2,
    updated_date = now()
WHERE id = $1;

-- name: SetJobPlanArtifacts :exec
-- The bundle a plan step stored for its apply step, and its sha256. Written by
-- the executor only; cleared when the apply restores it or the run ends.
UPDATE job
SET terraform_plan_artifacts = $2,
    terraform_plan_artifacts_checksum = $3,
    updated_date = now()
WHERE id = $1;

-- name: ClearJobPlanArtifacts :exec
UPDATE job
SET terraform_plan_artifacts = NULL,
    terraform_plan_artifacts_checksum = NULL,
    updated_date = now()
WHERE id = $1;

-- name: CancelOpenSteps :exec
-- A cancelled run leaves no step pending or running, matching upstream's
-- deleteJobContext, so the run page does not show work that will never happen.
UPDATE step
SET status = 'cancelled'
WHERE job_id = $1 AND status IN ('pending', 'running');

-- name: SetJobPRDetails :one
UPDATE job
SET pr_number = $2,
    pr_apply_enabled = $3,
    command_comment_id = $4,
    updated_date = now()
WHERE id = $1
RETURNING *;

-- name: ClaimJobPRComment :one
-- Claims one terminal pull-request run whose result has not been posted. The
-- claim marker is reclaimable after five minutes, so a crashed replica does
-- not strand a run; a failed post is retried after ten minutes.
UPDATE job
SET pr_comment_id = 'posting',
    updated_date = now()
WHERE id = (
    SELECT id FROM job
    WHERE pr_number IS NOT NULL AND pr_number > 0
      AND LOWER(status) IN ('completed', 'failed', 'cancelled', 'canceled',
                            'nochanges', 'rejected', 'notexecuted', 'neverexecuted')
      AND (pr_comment_id IS NULL
           OR (pr_comment_id = 'posting' AND updated_date < now() - interval '5 minutes'))
      AND (pr_comment_error IS NULL OR updated_date < now() - interval '10 minutes')
    ORDER BY id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: RecordJobPRComment :exec
UPDATE job
SET pr_comment_id = $2,
    pr_comment_error = $3,
    updated_date = now()
WHERE id = $1;

-- name: FindReusablePlanPRComment :one
-- A replan updates the previous plan comment on the same pull request instead
-- of stacking a new one; apply comments are never reused.
SELECT pr_comment_id FROM job
WHERE workspace_id = $1 AND pr_number = $2 AND id <> $3
  AND auto_apply = false
  AND pr_comment_id IS NOT NULL AND pr_comment_id <> 'posting'
ORDER BY id DESC
LIMIT 1;

-- name: SetJobOverrideSource :one
UPDATE job
SET override_source = $2,
    override_branch = $3,
    updated_date = now()
WHERE id = $1
RETURNING *;

-- name: UpdateJobOutput :exec
UPDATE job
SET output = $2,
    updated_date = now()
WHERE id = $1;

-- name: UpdateJobPlanChanges :one
UPDATE job
SET plan_changes = $2,
    updated_date = now()
WHERE id = $1
RETURNING *;

-- name: ApproveJob :one
UPDATE job
SET approved_by = $2,
    approved_at = now(),
    status = 'pending',
    updated_date = now()
WHERE id = $1
RETURNING *;

-- name: SetWorkspaceLastJob :exec
-- The status shown is the one of the run that holds the workspace's queue: the
-- oldest job that is not finished. When every job is finished the latest job
-- decides, so an update of an older finished run does not bring its status
-- back. The caller's status is only a fallback for a workspace with no jobs.
UPDATE workspace AS w
SET last_job_status = COALESCE(
        (SELECT j.status FROM job AS j
         WHERE j.workspace_id = w.id
           AND j.status IN ('pending', 'waitingApproval', 'approved', 'queue', 'running')
         ORDER BY j.id ASC
         LIMIT 1),
        (SELECT j.status FROM job AS j
         WHERE j.workspace_id = w.id
         ORDER BY j.id DESC
         LIMIT 1),
        $2),
    last_job_date = COALESCE(
        (SELECT COALESCE(j.updated_date, j.created_date) FROM job AS j
         WHERE j.workspace_id = w.id
           AND j.status IN ('pending', 'waitingApproval', 'approved', 'queue', 'running')
         ORDER BY j.id ASC
         LIMIT 1),
        (SELECT COALESCE(j.updated_date, j.created_date) FROM job AS j
         WHERE j.workspace_id = w.id
         ORDER BY j.id DESC
         LIMIT 1),
        now()),
    updated_date = now()
WHERE w.id = $1;

-- name: ListActiveJobsByWorkspace :many
SELECT * FROM job
WHERE workspace_id = $1
  AND status IN ('pending', 'approved', 'running', 'queue', 'waitingApproval')
ORDER BY id DESC;

-- name: ListActiveJobsByOrganization :many
SELECT j.*
FROM job j
JOIN organization o ON o.id = j.organization_id
WHERE o.name = $1
  AND j.status IN ('pending', 'running', 'queue', 'waitingApproval')
ORDER BY j.id ASC;

-- name: ListArchivesByHistory :many
SELECT * FROM temp_archive WHERE history_id = $1 ORDER BY type;

-- name: UpdateHistoryOutput :exec
UPDATE history
SET output = $2,
    updated_date = now()
WHERE id = $1;

-- name: GetArchive :one
SELECT ta.id, ta.type, ta.history_id, h.workspace_id, w.organization_id
FROM temp_archive ta
JOIN history h ON h.id = ta.history_id
JOIN workspace w ON w.id = h.workspace_id
WHERE ta.id = $1;

-- name: CreateArchive :one
INSERT INTO temp_archive (id, type, history_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: DeleteArchive :exec
DELETE FROM temp_archive WHERE id = $1;

-- name: ListStepsByJob :many
SELECT * FROM step WHERE job_id = $1 ORDER BY step_number ASC;

-- name: GetStepByJobAndNumber :one
SELECT * FROM step
WHERE job_id = $1 AND step_number = $2
LIMIT 1;

-- name: GetPendingStepByJob :one
-- "running" is included so an executor that reclaims a crashed job resumes the
-- interrupted step instead of treating the job as finished.
SELECT * FROM step
WHERE job_id = $1 AND status IN ('pending', 'queue', 'running')
ORDER BY step_number ASC
LIMIT 1;

-- name: UpdateStepStatus :one
UPDATE step
SET status = $2
WHERE id = $1
RETURNING *;

-- name: UpdateStepOutput :exec
UPDATE step
SET output = $2
WHERE id = $1;

-- name: ClaimJobCommitStatus :one
-- Claims one finished run that a webhook started and whose commit status has
-- not been published. The update is the claim, so replicas never both post.
UPDATE job
SET commit_status_date = now(),
    updated_date = now()
WHERE id = (
    SELECT id FROM job
    WHERE commit_status_date IS NULL
      AND commit_id IS NOT NULL AND commit_id <> ''
      AND UPPER(via) NOT IN ('UI', 'CLI', 'SCHEDULE')
      AND LOWER(status) IN ('completed', 'nochanges', 'failed', 'cancelled',
                            'canceled', 'rejected')
    ORDER BY id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: PinJobResolvedVersion :execrows
-- Pins the version an active job resolved from its workspace constraint. Only
-- the first version wins, and only while the job is still active, matching
-- upstream's conditional update.
UPDATE job
SET resolved_terraform_version = $3,
    updated_date = now()
WHERE id = $1
  AND organization_id = $2
  AND status IN ('pending', 'waitingApproval', 'approved', 'queue', 'running')
  AND (resolved_terraform_version IS NULL OR resolved_terraform_version = $3);

-- name: ListDecidedJobsToWake :many
-- A decided run whose wake-up publish failed keeps its approval step pending
-- and never moves. The sweep republishes it. The lock exemption matters: a
-- run parked on a locked workspace is already requeued by the executor, and
-- the age window keeps a run an executor is about to start from being queued
-- twice (the job lock deduplicates a duplicate).
SELECT j.* FROM job AS j
JOIN workspace AS w ON w.id = j.workspace_id
WHERE j.status IN ('approved', 'rejected')
  AND NOT w.locked
  AND COALESCE(j.updated_date, j.created_date) < now() - interval '5 minutes'
  AND COALESCE(j.updated_date, j.created_date) > now() - interval '24 hours'
  AND EXISTS (
    SELECT 1 FROM step AS s
    WHERE s.job_id = j.id AND s.status = 'pending'
  )
ORDER BY j.id
LIMIT 100;
