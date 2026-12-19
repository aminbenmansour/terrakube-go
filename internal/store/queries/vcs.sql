-- name: GetVCSByCallback :one
SELECT * FROM vcs WHERE callback = $1 LIMIT 1;

-- name: UpdateVCSToken :one
UPDATE vcs
SET access_token = $2,
    refresh_token = $3,
    token_expiration = $4,
    status = $5,
    updated_date = now()
WHERE id = $1
RETURNING *;

-- name: ListVCSForRefresh :many
SELECT * FROM vcs
WHERE status = 'COMPLETED'
  AND refresh_token IS NOT NULL
  AND (
    (vcs_type IN ('BITBUCKET', 'GITLAB') AND updated_date <= now() - interval '60 minutes')
    OR (vcs_type = 'AZURE_DEVOPS' AND updated_date <= now() - interval '30 minutes')
  )
ORDER BY updated_date, id
LIMIT 100;

-- name: ListVCSByOrganization :many
SELECT * FROM vcs WHERE organization_id = $1 ORDER BY name, id;

-- name: GetVCS :one
SELECT * FROM vcs WHERE id = $1;

-- name: CreateVCS :one
INSERT INTO vcs (id, name, description, vcs_type, client_id, client_secret,
                 access_token, status, created_date, updated_date, callback,
                 redirect_url, endpoint, api_url, connection_type, private_key,
                 organization_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now(), now(), $9, $10, $11, $12, $13, $14, $15)
RETURNING *;

-- name: UpdateVCS :one
UPDATE vcs
SET name = $2,
    description = $3,
    vcs_type = $4,
    client_id = $5,
    client_secret = $6,
    access_token = $7,
    status = $8,
    callback = $9,
    redirect_url = $10,
    endpoint = $11,
    api_url = $12,
    connection_type = $13,
    private_key = $14,
    updated_date = now(),
    updated_by = $15
WHERE id = $1
RETURNING *;

-- name: DeleteVCS :exec
DELETE FROM vcs WHERE id = $1;

-- Deleting a provider in use unlinks its workspaces instead of failing, which
-- is what upstream does through the mapped relationship.
-- name: ClearWorkspaceVCS :exec
UPDATE workspace SET vcs_id = NULL WHERE vcs_id = $1;

-- name: ListWorkspaceIDsByVCS :many
SELECT id FROM workspace WHERE vcs_id = $1 ORDER BY name, id;

-- name: ListVCSSecrets :many
SELECT id, client_secret, access_token, refresh_token, private_key FROM vcs;

-- name: ListVCSSecretsAfter :many
SELECT id, client_secret, access_token, refresh_token, private_key
FROM vcs WHERE id > $1 ORDER BY id LIMIT $2;

-- name: SetVCSSecrets :exec
UPDATE vcs
SET client_secret = $2, access_token = $3, refresh_token = $4, private_key = $5
WHERE id = $1
  AND client_secret IS NOT DISTINCT FROM $6
  AND access_token IS NOT DISTINCT FROM $7
  AND refresh_token IS NOT DISTINCT FROM $8
  AND private_key IS NOT DISTINCT FROM $9;
