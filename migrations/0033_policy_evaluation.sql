-- Policy evaluation results and overrides, mirroring upstream's OPA policy
-- tables. One evaluation row aggregates every policy set checked for a plan
-- step; the per-set violations JSON lives in object storage (storage_uri).
--
-- workspace.policy_compliance_status already exists from 0001_core.sql.

CREATE TABLE policy_evaluation (
    id                         varchar(36) PRIMARY KEY,
    job_id                     bigint NOT NULL REFERENCES job (id),
    step_id                    varchar(36) NOT NULL REFERENCES step (id),
    status                     varchar(50) NOT NULL,
    passed_rules               integer NOT NULL DEFAULT 0,
    warning_rules              integer NOT NULL DEFAULT 0,
    soft_mandatory_violations  integer NOT NULL DEFAULT 0,
    hard_mandatory_violations  integer NOT NULL DEFAULT 0,
    shadow_hard_violations     integer NOT NULL DEFAULT 0,
    shadow_soft_violations     integer NOT NULL DEFAULT 0,
    storage_uri                varchar(1024),
    created_date               timestamptz,
    updated_date               timestamptz,
    created_by                 varchar(255),
    updated_by                 varchar(255)
);

CREATE INDEX idx_eval_job ON policy_evaluation (job_id);

-- Upstream reuses the row for a job/step (findByJobAndStep) but has no
-- constraint; the unique index makes the executor's upsert idempotent.
CREATE UNIQUE INDEX idx_eval_job_step ON policy_evaluation (job_id, step_id);

CREATE TABLE policy_override (
    id             varchar(36) PRIMARY KEY,
    evaluation_id  varchar(36) NOT NULL UNIQUE REFERENCES policy_evaluation (id) ON DELETE CASCADE,
    overridden_by  varchar(255) NOT NULL,
    overridden_at  timestamptz NOT NULL,
    justification  text NOT NULL,
    created_date   timestamptz,
    updated_date   timestamptz,
    created_by     varchar(255),
    updated_by     varchar(255)
);
