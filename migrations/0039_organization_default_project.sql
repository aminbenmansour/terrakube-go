-- Upstream 2.35.0 adds the organization's default project, used to preselect a
-- project when a workspace is created and to assign unassigned workspaces.
ALTER TABLE organization ADD COLUMN default_project_id varchar(36);
