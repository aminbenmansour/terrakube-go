-- The shared repository webhook introduced upstream in 2.31. One row per
-- normalized repository URL, registered once for every migrated workspace, so
-- several workspaces on the same repository share a single provider hook.
-- webhook.migrated_v2 marks the workspace rows that use it.

CREATE TABLE repo_webhook (
    id             varchar(36) PRIMARY KEY,
    repository_url varchar(1024) NOT NULL,
    remote_hook_id varchar(220),
    webhook_secret varchar(36) NOT NULL,
    vcs_id         varchar(36) REFERENCES vcs (id),
    created_date   timestamp with time zone,
    updated_date   timestamp with time zone,
    created_by     varchar(128),
    updated_by     varchar(128)
);

CREATE UNIQUE INDEX idx_repo_webhook_repository_url ON repo_webhook (repository_url);

-- Accepted v2 deliveries. Upstream keeps this ledger for retry and debugging;
-- this API dispatches synchronously and records the outcome.
CREATE TABLE repo_webhook_delivery (
    id              varchar(36) PRIMARY KEY,
    repo_webhook_id varchar(36) NOT NULL
                    CONSTRAINT fk_repo_webhook_delivery_repo_webhook_id
                    REFERENCES repo_webhook (id) ON DELETE CASCADE,
    payload         text,
    headers         text,
    status          varchar(20) NOT NULL DEFAULT 'PENDING',
    attempt_count   integer NOT NULL DEFAULT 0,
    last_attempt_at timestamp with time zone,
    next_attempt_at timestamp with time zone,
    last_error      text,
    created_date    timestamp with time zone,
    updated_date    timestamp with time zone,
    created_by      varchar(128),
    updated_by      varchar(128)
);

CREATE INDEX idx_repo_webhook_delivery_status ON repo_webhook_delivery (status);
