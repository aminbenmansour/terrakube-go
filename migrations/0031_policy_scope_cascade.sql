-- A policy attachment or exemption points at a workspace, project or tag.
-- Deleting that target (or the organization that owns it) must remove the
-- scope row too, otherwise the reference aborts the delete. Upstream's JPA
-- removes the rows in the service layer; its foreign keys have no cascade, so
-- deleting an organization with a scoped policy set fails there as well.

ALTER TABLE policy_attachment
    DROP CONSTRAINT policy_attachment_workspace_id_fkey,
    ADD CONSTRAINT policy_attachment_workspace_id_fkey
        FOREIGN KEY (workspace_id) REFERENCES workspace (id) ON DELETE CASCADE,
    DROP CONSTRAINT policy_attachment_project_id_fkey,
    ADD CONSTRAINT policy_attachment_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES project (id) ON DELETE CASCADE,
    DROP CONSTRAINT policy_attachment_tag_id_fkey,
    ADD CONSTRAINT policy_attachment_tag_id_fkey
        FOREIGN KEY (tag_id) REFERENCES tag (id) ON DELETE CASCADE;

ALTER TABLE policy_exemption
    DROP CONSTRAINT policy_exemption_workspace_id_fkey,
    ADD CONSTRAINT policy_exemption_workspace_id_fkey
        FOREIGN KEY (workspace_id) REFERENCES workspace (id) ON DELETE CASCADE,
    DROP CONSTRAINT policy_exemption_project_id_fkey,
    ADD CONSTRAINT policy_exemption_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES project (id) ON DELETE CASCADE;
