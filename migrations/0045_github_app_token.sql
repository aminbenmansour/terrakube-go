-- Upstream's GitHub App token table and the module column that references it.
-- The API does not mint or cache these tokens; the schema keeps imported rows
-- and upstream tooling compatible.

CREATE TABLE github_app_token (
    id              varchar(36) PRIMARY KEY,
    owner           varchar(255) NOT NULL,
    installation_id varchar(64)  NOT NULL,
    token           varchar(4096),
    app_id          varchar(36),
    expires_at      timestamptz,
    created_date    timestamptz  NOT NULL DEFAULT now(),
    updated_date    timestamptz  NOT NULL DEFAULT now(),
    created_by      varchar(128),
    updated_by      varchar(128)
);

CREATE INDEX index_app_id_owner ON github_app_token (app_id, owner);
CREATE INDEX index_app_id_installation_id ON github_app_token (app_id, installation_id);

ALTER TABLE module
    ADD COLUMN github_app_token_id varchar(36)
        REFERENCES github_app_token (id) ON DELETE SET NULL;
