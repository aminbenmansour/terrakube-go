-- name: ListProjectsByOrganization :many
SELECT * FROM project WHERE organization_id = $1 ORDER BY name;

-- name: GetProject :one
SELECT * FROM project WHERE id = $1;

-- name: GetProjectByName :one
SELECT * FROM project WHERE organization_id = $1 AND name = $2;

-- name: CreateProject :one
INSERT INTO project (id, name, description, organization_id, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateProject :one
UPDATE project
SET name = $2,
    description = $3,
    updated_date = now(),
    updated_by = $4
WHERE id = $1
RETURNING *;

-- name: DeleteProject :exec
DELETE FROM project WHERE id = $1;
