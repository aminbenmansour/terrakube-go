-- Retention sweeps for bookkeeping tables that would otherwise grow forever.
-- The API's leader runs them daily, mirroring upstream's notification outbox,
-- run trigger event and policy evaluation retention jobs. A row is only pruned
-- once it is terminal and older than the cutoff.

-- name: PruneNotificationOutbox :execrows
DELETE FROM notification_outbox
WHERE status IN ('SENT', 'FAILED', 'SKIPPED')
  AND created_date < $1;

-- name: PruneRunTriggerEvents :execrows
DELETE FROM run_trigger_event
WHERE status IN ('PROCESSED', 'FAILED')
  AND created_date < $1;

-- name: ListPolicyEvaluationStorageURIs :many
-- The violations JSON archive goes with its evaluation row.
SELECT storage_uri FROM policy_evaluation
WHERE created_date < $1
  AND storage_uri IS NOT NULL;

-- name: PrunePolicyEvaluations :execrows
-- policy_override cascades from policy_evaluation.
DELETE FROM policy_evaluation
WHERE created_date < $1;
