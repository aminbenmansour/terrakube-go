-- name: ListPolicySets :many
SELECT * FROM policy_set ORDER BY name, id;

-- name: ListPolicySetsByOrganization :many
SELECT * FROM policy_set WHERE organization_id = $1 ORDER BY name, id;

-- name: ListPolicySetsByOrganizations :many
SELECT * FROM policy_set
WHERE organization_id = ANY(sqlc.arg(organization_ids)::text[])
ORDER BY name, id;

-- name: ListPolicySetIDsByNotificationConfiguration :many
SELECT id FROM policy_set WHERE notification_configuration_id = $1 ORDER BY id;

-- name: GetPolicySet :one
SELECT * FROM policy_set WHERE id = $1;

-- name: CreatePolicySet :one
INSERT INTO policy_set (id, name, description, enforcement_level,
                        shadow_enforcement_level, override_team, global,
                        repository, branch, folder, vcs_id, organization_id,
                        notification_configuration_id, created_date,
                        updated_date, created_by, updated_by, opa_version)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, now(),
        now(), $14, $14, $15)
RETURNING *;

-- name: UpdatePolicySet :one
UPDATE policy_set
SET name = $2,
    description = $3,
    enforcement_level = $4,
    shadow_enforcement_level = $5,
    override_team = $6,
    global = $7,
    repository = $8,
    branch = $9,
    folder = $10,
    vcs_id = $11,
    notification_configuration_id = $12,
    opa_version = $13,
    updated_date = now(),
    updated_by = $14
WHERE id = $1
RETURNING *;

-- name: DeletePolicySet :exec
DELETE FROM policy_set WHERE id = $1;

-- name: ListPolicyAttachments :many
SELECT * FROM policy_attachment WHERE policy_set_id = $1 ORDER BY id;

-- name: GetPolicyAttachment :one
SELECT * FROM policy_attachment WHERE id = $1;

-- name: CreatePolicyAttachment :one
INSERT INTO policy_attachment (id, policy_set_id, workspace_id, project_id,
                               tag_id, created_date, updated_date, created_by,
                               updated_by)
VALUES ($1, $2, $3, $4, $5, now(), now(), $6, $6)
RETURNING *;

-- name: UpdatePolicyAttachment :one
UPDATE policy_attachment
SET workspace_id = $2,
    project_id = $3,
    tag_id = $4,
    updated_date = now(),
    updated_by = $5
WHERE id = $1
RETURNING *;

-- name: DeletePolicyAttachment :exec
DELETE FROM policy_attachment WHERE id = $1;

-- name: ListPolicySetParameters :many
SELECT * FROM policy_set_parameter WHERE policy_set_id = $1 ORDER BY parameter_key, id;

-- name: GetPolicySetParameter :one
SELECT * FROM policy_set_parameter WHERE id = $1;

-- name: CreatePolicySetParameter :one
INSERT INTO policy_set_parameter (id, policy_set_id, parameter_key,
                                  parameter_value, description, created_date,
                                  updated_date, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, now(), now(), $6, $6)
RETURNING *;

-- name: UpdatePolicySetParameter :one
UPDATE policy_set_parameter
SET parameter_key = $2,
    parameter_value = $3,
    description = $4,
    updated_date = now(),
    updated_by = $5
WHERE id = $1
RETURNING *;

-- name: DeletePolicySetParameter :exec
DELETE FROM policy_set_parameter WHERE id = $1;

-- name: ListPolicyExemptionsByOrganization :many
SELECT * FROM policy_exemption WHERE organization_id = $1 ORDER BY rule_id, id;

-- name: ListPolicyExemptionsByPolicySet :many
SELECT * FROM policy_exemption WHERE policy_set_id = $1 ORDER BY rule_id, id;

-- name: GetPolicyExemption :one
SELECT * FROM policy_exemption WHERE id = $1;

-- name: CreatePolicyExemption :one
INSERT INTO policy_exemption (id, policy_set_id, rule_id, workspace_id,
                              project_id, ticket_reference, justification,
                              expires_at, organization_id, created_date,
                              updated_date, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), now(), $10, $10)
RETURNING *;

-- name: UpdatePolicyExemption :one
UPDATE policy_exemption
SET rule_id = $2,
    workspace_id = $3,
    project_id = $4,
    ticket_reference = $5,
    justification = $6,
    expires_at = $7,
    updated_date = now(),
    updated_by = $8
WHERE id = $1
RETURNING *;

-- name: DeletePolicyExemption :exec
DELETE FROM policy_exemption WHERE id = $1;

-- name: ListPolicySetsForWorkspace :many
-- Cumulative resolution, as upstream's PolicyResolutionService: global sets
-- plus attachments on the workspace, its project and its tags.
SELECT DISTINCT ps.*
FROM policy_set ps
WHERE ps.organization_id = $1
  AND (
    ps.global = true
    OR EXISTS (SELECT 1 FROM policy_attachment pa
               WHERE pa.policy_set_id = ps.id AND pa.workspace_id = $2)
    OR EXISTS (SELECT 1 FROM policy_attachment pa
               WHERE pa.policy_set_id = ps.id AND pa.project_id = $3)
    OR EXISTS (SELECT 1 FROM policy_attachment pa
               JOIN workspacetag wt ON wt.tag_id = pa.tag_id
               WHERE pa.policy_set_id = ps.id AND wt.workspace_id = $2)
  )
ORDER BY ps.name, ps.id;

-- name: ListActivePolicyExemptions :many
SELECT * FROM policy_exemption
WHERE organization_id = $1
  AND (expires_at IS NULL OR expires_at > now())
  AND (
    (workspace_id = $2)
    OR (project_id = $3)
    OR (workspace_id IS NULL AND project_id IS NULL)
  )
ORDER BY rule_id, id;

-- name: GetPolicyEvaluationByJobAndStep :one
SELECT * FROM policy_evaluation WHERE job_id = $1 AND step_id = $2;

-- name: UpsertPolicyEvaluation :one
INSERT INTO policy_evaluation (id, job_id, step_id, status, passed_rules,
                               warning_rules, soft_mandatory_violations,
                               hard_mandatory_violations,
                               shadow_hard_violations, shadow_soft_violations,
                               storage_uri, created_date, updated_date,
                               created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, now(), now(), $12, $12)
ON CONFLICT (job_id, step_id) DO UPDATE
SET status = EXCLUDED.status,
    passed_rules = EXCLUDED.passed_rules,
    warning_rules = EXCLUDED.warning_rules,
    soft_mandatory_violations = EXCLUDED.soft_mandatory_violations,
    hard_mandatory_violations = EXCLUDED.hard_mandatory_violations,
    shadow_hard_violations = EXCLUDED.shadow_hard_violations,
    shadow_soft_violations = EXCLUDED.shadow_soft_violations,
    storage_uri = EXCLUDED.storage_uri,
    updated_date = now(),
    updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: ListPolicyEvaluationsByJob :many
SELECT pe.*, po.id AS override_id
FROM policy_evaluation pe
LEFT JOIN policy_override po ON po.evaluation_id = pe.id
WHERE pe.job_id = $1
ORDER BY pe.created_date, pe.id;

-- name: GetPolicyEvaluation :one
SELECT pe.*, po.id AS override_id
FROM policy_evaluation pe
LEFT JOIN policy_override po ON po.evaluation_id = pe.id
WHERE pe.id = $1;

-- name: SetPolicyEvaluationStatus :one
UPDATE policy_evaluation
SET status = $2, updated_date = now()
WHERE id = $1
RETURNING *;

-- name: CreatePolicyOverride :one
INSERT INTO policy_override (id, evaluation_id, overridden_by, overridden_at,
                             justification, created_date, updated_date,
                             created_by, updated_by)
VALUES ($1, $2, $3, now(), $4, now(), now(), $3, $3)
RETURNING *;

-- name: GetPolicyOverrideByEvaluation :one
SELECT * FROM policy_override WHERE evaluation_id = $1;

-- name: UpdateWorkspacePolicyCompliance :exec
UPDATE workspace
SET policy_compliance_status = $2, updated_date = now()
WHERE id = $1;
