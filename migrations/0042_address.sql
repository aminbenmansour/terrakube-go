-- Upstream's CLI addresses (2.26, extended in 2.33): a run may name resources it
-- targets or replaces. The address rows are what the executor turns into
-- -target/-replace flags; the job columns keep the requested lists for the run
-- details.
ALTER TABLE job ADD COLUMN target_addrs text;
ALTER TABLE job ADD COLUMN replace_addrs text;

CREATE TABLE address (
    id           varchar(36) PRIMARY KEY,
    name         varchar(256) NOT NULL,
    type         varchar(16)  NOT NULL,
    created_date timestamptz,
    updated_date timestamptz,
    created_by   varchar(128),
    updated_by   varchar(128),
    job_id       bigint       NOT NULL REFERENCES job (id) ON DELETE CASCADE
);

CREATE INDEX address_job_idx ON address (job_id);
