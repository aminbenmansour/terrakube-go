-- name: GetOrganization :one
SELECT * FROM organization WHERE id = $1;

-- name: GetOrganizationByName :one
SELECT * FROM organization WHERE name = $1;

-- name: CreateOrganization :one
INSERT INTO organization (id, name, description, disabled, execution_mode, icon)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateOrganization :one
UPDATE organization
SET name = $2,
    description = $3,
    disabled = $4,
    execution_mode = $5,
    icon = $6,
    default_project_id = $7
WHERE id = $1
RETURNING *;

-- name: DeleteOrganization :exec
DELETE FROM organization WHERE id = $1;

-- name: OrganizationNameTaken :one
SELECT EXISTS (
    SELECT 1 FROM organization WHERE lower(name) = lower(sqlc.arg(name))
);

-- name: OrganizationNameTakenByOther :one
SELECT EXISTS (
    SELECT 1 FROM organization
    WHERE lower(name) = lower(sqlc.arg(name)) AND id <> sqlc.arg(id)
);
