-- Upstream's Project extends GenericAuditFields, so it carries the same audit
-- columns as workspace, template and the other management resources.
ALTER TABLE project
    ADD COLUMN created_date timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN created_by   varchar(128),
    ADD COLUMN updated_date timestamptz,
    ADD COLUMN updated_by   varchar(128);
