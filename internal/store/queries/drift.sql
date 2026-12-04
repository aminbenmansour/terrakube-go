-- Drift evaluation scans workspaces that have a completed run with a saved
-- plan and dispatches a policyEvaluation-only job, mirroring upstream's
-- PolicyDriftEvaluationJob.

-- name: ListPolicyDriftCandidates :many
-- One row per workspace eligible for drift evaluation, with the completed run
-- and plan step the evaluation reads. A workspace is skipped when it is
-- deleted or locked, has never run, has an active run, or had a drift job
-- inside the cooldown window.
SELECT w.*, src.job_id, src.step_id
FROM workspace w
JOIN LATERAL (
    SELECT j.id AS job_id, s.id AS step_id
    FROM job j
    JOIN step s ON s.job_id = j.id AND s.step_number = 100
    WHERE j.workspace_id = w.id
      AND j.status = 'completed'
      AND j.deleted = false
      AND j.via <> 'DRIFT'
    ORDER BY j.id DESC
    LIMIT 1
) src ON true
WHERE w.deleted = false
  AND w.locked = false
  AND w.last_job_status <> 'NeverExecuted'
  AND NOT EXISTS (
      SELECT 1 FROM job active
      WHERE active.workspace_id = w.id
        AND active.status IN ('pending', 'queue', 'running', 'waitingApproval')
  )
  AND NOT EXISTS (
      SELECT 1 FROM job recent
      WHERE recent.workspace_id = w.id
        AND recent.via = 'DRIFT'
        AND recent.created_date > now() - make_interval(hours => $1)
  )
ORDER BY w.id;

-- name: CountActiveDriftJobs :one
SELECT count(*) FROM job
WHERE via = 'DRIFT'
  AND status IN ('pending', 'queue', 'running');
