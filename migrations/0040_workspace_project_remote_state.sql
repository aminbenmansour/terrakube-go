-- Upstream 2.35.0 lets a workspace share its state with every workspace of its
-- project, as an alternative to organization-wide sharing (#3939).
ALTER TABLE workspace ADD COLUMN project_remote_state boolean NOT NULL DEFAULT false;
