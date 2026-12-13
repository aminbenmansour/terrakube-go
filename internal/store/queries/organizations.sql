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

-- name: ListOrganizationRelationshipIDs :many
-- Elide emits every to-many relationship of the organization with its id list,
-- even in the collection, so the UI can follow one without a second request.
-- The soft-deleted rows are excluded exactly where upstream's @SQLRestriction
-- hides them (workspace and job); everything else is listed in full.
SELECT
  o.id AS organization_id,
  COALESCE((SELECT array_agg(a.id ORDER BY a.id) FROM agent a WHERE a.organization_id = o.id), '{}'::text[])::text[] AS agent,
  COALESCE((SELECT array_agg(c.id ORDER BY c.id) FROM collection c WHERE c.organization_id = o.id), '{}'::text[])::text[] AS collection,
  COALESCE((SELECT array_agg(g.id ORDER BY g.id) FROM globalvar g WHERE g.organization_id = o.id), '{}'::text[])::text[] AS globalvar,
  COALESCE((SELECT array_agg(j.id::text ORDER BY j.id) FROM job j WHERE j.organization_id = o.id AND j.deleted = false), '{}'::text[])::text[] AS job,
  COALESCE((SELECT array_agg(m.id ORDER BY m.id) FROM module m WHERE m.organization_id = o.id), '{}'::text[])::text[] AS module,
  COALESCE((SELECT array_agg(n.id ORDER BY n.id) FROM notification_configuration n WHERE n.organization_id = o.id), '{}'::text[])::text[] AS notification_configuration,
  COALESCE((SELECT array_agg(pe.id ORDER BY pe.id) FROM policy_exemption pe WHERE pe.organization_id = o.id), '{}'::text[])::text[] AS policy_exemption,
  COALESCE((SELECT array_agg(ps.id ORDER BY ps.id) FROM policy_set ps WHERE ps.organization_id = o.id), '{}'::text[])::text[] AS policy_set,
  COALESCE((SELECT array_agg(p.id ORDER BY p.id) FROM project p WHERE p.organization_id = o.id), '{}'::text[])::text[] AS project,
  COALESCE((SELECT array_agg(pr.id ORDER BY pr.id) FROM provider pr WHERE pr.organization_id = o.id), '{}'::text[])::text[] AS provider,
  COALESCE((SELECT array_agg(s.id ORDER BY s.id) FROM ssh s WHERE s.organization_id = o.id), '{}'::text[])::text[] AS ssh,
  COALESCE((SELECT array_agg(t.id ORDER BY t.id) FROM tag t WHERE t.organization_id = o.id), '{}'::text[])::text[] AS tag,
  COALESCE((SELECT array_agg(tm.id ORDER BY tm.id) FROM team tm WHERE tm.organization_id = o.id), '{}'::text[])::text[] AS team,
  COALESCE((SELECT array_agg(tp.id ORDER BY tp.id) FROM template tp WHERE tp.organization_id = o.id), '{}'::text[])::text[] AS template,
  COALESCE((SELECT array_agg(v.id ORDER BY v.id) FROM vcs v WHERE v.organization_id = o.id), '{}'::text[])::text[] AS vcs,
  COALESCE((SELECT array_agg(w.id ORDER BY w.id) FROM workspace w WHERE w.organization_id = o.id AND w.deleted = false), '{}'::text[])::text[] AS workspace
FROM organization o
WHERE o.id = ANY(sqlc.arg(organization_ids)::text[])
ORDER BY o.id;
