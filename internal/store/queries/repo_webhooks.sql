-- The shared repository webhook (upstream 2.31): one provider hook per
-- normalized repository URL, registered once for every workspace whose webhook
-- row is migrated_v2.

-- name: GetRepoWebhook :one
SELECT * FROM repo_webhook WHERE id = $1;

-- name: GetRepoWebhookByURL :one
SELECT * FROM repo_webhook WHERE repository_url = $1;

-- name: CreateRepoWebhook :one
INSERT INTO repo_webhook (id, repository_url, remote_hook_id, webhook_secret, vcs_id,
                          created_date, updated_date)
VALUES ($1, $2, $3, $4, $5, now(), now())
RETURNING *;

-- name: UpdateRepoWebhookRemoteHook :one
UPDATE repo_webhook
SET remote_hook_id = $2,
    updated_date = now()
WHERE id = $1
RETURNING *;

-- name: DeleteRepoWebhook :exec
DELETE FROM repo_webhook WHERE id = $1;

-- name: ListRepoWebhooksByVCS :many
SELECT * FROM repo_webhook WHERE vcs_id = $1 ORDER BY repository_url;

-- name: UpdateRepoWebhookVCS :one
UPDATE repo_webhook
SET vcs_id = $2,
    updated_date = now()
WHERE id = $1
RETURNING *;

-- name: ListWorkspacesWithMigratedWebhook :many
SELECT w.*
FROM workspace w
JOIN webhook h ON h.workspace_id = w.id
WHERE h.migrated_v2 = true
  AND w.deleted = false
ORDER BY w.created_date, w.id;

-- name: CreateRepoWebhookDelivery :one
INSERT INTO repo_webhook_delivery (id, repo_webhook_id, payload, headers, status,
                                   attempt_count, last_attempt_at, created_date, updated_date)
VALUES ($1, $2, $3, $4, $5, $6, now(), now(), now())
RETURNING *;

-- name: UpdateRepoWebhookDeliveryStatus :exec
UPDATE repo_webhook_delivery
SET status = $2,
    attempt_count = $3,
    last_error = $4,
    updated_date = now()
WHERE id = $1;
