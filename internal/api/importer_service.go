package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type importerSensitiveVariable struct {
	SourceVariableID *string `json:"sourceVariableId"`
	Value            *string `json:"value"`
}

type importerWorkspaceRequest struct {
	ID                    string                      `json:"id"`
	OrganizationID        string                      `json:"organizationId"`
	Organization          string                      `json:"organization"`
	VcsID                 *string                     `json:"vcsId"`
	Branch                *string                     `json:"branch"`
	Folder                *string                     `json:"folder"`
	TerraformVersion      *string                     `json:"terraformVersion"`
	Name                  *string                     `json:"name"`
	Source                *string                     `json:"source"`
	Description           *string                     `json:"description"`
	ExecutionMode         *string                     `json:"executionMode"`
	VariableCollectionIDs []string                    `json:"variableCollectionIds"`
	SensitiveVariables    []importerSensitiveVariable `json:"sensitiveVariables"`
}

func (h *importerHandler) runImport(ctx context.Context, client *tfcClient, req importerWorkspaceRequest, caller *string) (string, error) {
	organizationUUID, err := uuid.Parse(req.OrganizationID)
	if err != nil {
		return "", err
	}
	organizationID := organizationUUID.String()

	organization, err := h.a.deps.Store.GetOrganization(ctx, organizationID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return importerWorkspaceCreationError(errors.New("organization not found")), nil
		}
		return "", err
	}

	if req.Name == nil {
		return importerWorkspaceCreationError(errors.New("name is required")), nil
	}

	params, err := h.buildImportedWorkspace(ctx, req, organization.ID, caller)
	if err != nil {
		return "", err
	}
	workspace, err := h.a.deps.Store.CreateWorkspace(ctx, params)
	if err != nil {
		return importerWorkspaceCreationError(err), nil
	}

	result := "<li>Workspace created successfully.</li>"
	result += h.importCollections(ctx, req, organizationID, workspace.ID)
	result += h.importVariables(ctx, client, req, workspace.ID)
	result += h.importTags(ctx, client, req, organizationID, workspace.ID)
	stateResult, err := h.importState(ctx, client, req, organizationID, workspace.ID, caller)
	if err != nil {
		return "", err
	}
	return result + stateResult, nil
}

func importerWorkspaceCreationError(err error) string {
	return "<li>There was an error creating the workspace:" + importerEscapeHTML(err.Error()) + "</li>"
}

func (h *importerHandler) buildImportedWorkspace(ctx context.Context, req importerWorkspaceRequest, organizationID string, caller *string) (store.CreateWorkspaceParams, error) {
	params := store.CreateWorkspaceParams{
		ID:                uuid.NewString(),
		Name:              *req.Name,
		Description:       req.Description,
		TerraformVersion:  req.TerraformVersion,
		IacType:           "terraform",
		OrganizationID:    organizationID,
		GlobalRemoteState: true,
		CreatedBy:         caller,
	}

	executionMode := "remote"
	if derefString(req.ExecutionMode) == "local" {
		executionMode = "local"
	}
	params.ExecutionMode = &executionMode

	if req.VcsID != nil && *req.VcsID != "" {
		vcsUUID, err := uuid.Parse(*req.VcsID)
		if err != nil {
			return store.CreateWorkspaceParams{}, err
		}
		vcs, err := h.a.deps.Store.GetVCS(ctx, vcsUUID.String())
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return store.CreateWorkspaceParams{}, err
		}
		if err == nil {
			vcsID := vcs.ID
			params.VcsID = &vcsID
		}
		branch := "main"
		if req.Branch != nil {
			branch = *req.Branch
		}
		params.Branch = &branch
		params.Folder = req.Folder
		params.Source = req.Source
	} else {
		branch := "remote-content"
		source := "empty"
		params.Branch = &branch
		params.Source = &source
	}
	return params, nil
}

func importerCollectionsLinkError(err error) string {
	return "<li><b>Warning:</b> There was an error linking variable collections:" + importerEscapeHTML(err.Error()) + "</li>"
}

func (h *importerHandler) importCollections(ctx context.Context, req importerWorkspaceRequest, organizationID, workspaceID string) string {
	if len(req.VariableCollectionIDs) == 0 {
		return "<li>No variable collections selected.</li>"
	}
	unique := make([]string, 0, len(req.VariableCollectionIDs))
	seen := make(map[string]bool, len(req.VariableCollectionIDs))
	for _, raw := range req.VariableCollectionIDs {
		if strings.TrimSpace(raw) == "" || seen[raw] {
			continue
		}
		seen[raw] = true
		unique = append(unique, raw)
	}
	if len(unique) == 0 {
		return "<li>No variable collections selected.</li>"
	}

	linked := make(map[string]bool)
	referencesLoaded := false
	loadLinked := func() error {
		if referencesLoaded {
			return nil
		}
		references, err := h.a.deps.Store.ListReferencesByWorkspace(ctx, workspaceID)
		if err != nil {
			return err
		}
		for _, reference := range references {
			linked[reference.CollectionID] = true
		}
		referencesLoaded = true
		return nil
	}

	var warnings strings.Builder
	linkedCount := 0
	for _, raw := range unique {
		collectionUUID, err := uuid.Parse(raw)
		if err != nil {
			warnings.WriteString("<li><b>Warning:</b> Skipped invalid variable collection ID: " + importerEscapeHTML(raw) + "</li>")
			continue
		}
		collectionID := collectionUUID.String()
		collection, err := h.a.deps.Store.GetCollection(ctx, collectionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				warnings.WriteString("<li><b>Warning:</b> Variable collection was not found: " + collectionID + "</li>")
				continue
			}
			return importerCollectionsLinkError(err)
		}
		if collection.OrganizationID != organizationID {
			warnings.WriteString("<li><b>Warning:</b> Skipped variable collection outside the destination organization: " + collectionID + "</li>")
			continue
		}
		if err := loadLinked(); err != nil {
			return importerCollectionsLinkError(err)
		}
		if linked[collection.ID] {
			continue
		}
		description := "Reference created during Terraform Cloud import for collection " + collection.Name
		if _, err := h.a.deps.Store.CreateReference(ctx, store.CreateReferenceParams{
			ID:           uuid.NewString(),
			Description:  &description,
			WorkspaceID:  workspaceID,
			CollectionID: collection.ID,
		}); err != nil {
			warnings.WriteString("<li><b>Warning:</b> Failed to link variable collection: " + collectionID + "</li>")
			continue
		}
		linked[collection.ID] = true
		linkedCount++
	}

	if linkedCount > 0 {
		return fmt.Sprintf("<li>Variable collections linked successfully: %d</li>", linkedCount) + warnings.String()
	}
	if warnings.Len() == 0 {
		return "<li>No new variable collections to link.</li>"
	}
	return warnings.String()
}

func importerVariableError(err error) string {
	return "<li>There was an error importing the variables:" + importerEscapeHTML(err.Error()) + "</li>"
}

func (h *importerHandler) importVariables(ctx context.Context, client *tfcClient, req importerWorkspaceRequest, workspaceID string) string {
	variables, err := client.getVariables(ctx, req.ID)
	if err != nil {
		return importerVariableError(err)
	}
	selections := make(map[string]string)
	for _, selected := range req.SensitiveVariables {
		if selected.SourceVariableID == nil || strings.TrimSpace(*selected.SourceVariableID) == "" {
			continue
		}
		sourceID := *selected.SourceVariableID
		if _, exists := selections[sourceID]; exists {
			continue
		}
		selections[sourceID] = derefString(selected.Value)
	}

	importedCount := 0
	incompleteSensitiveCount := 0
	discardedSensitiveCount := 0
	for _, variable := range variables {
		if variable == nil || variable.Attributes == nil {
			continue
		}
		attrs := variable.Attributes
		value := derefString(attrs.Value)
		if attrs.Sensitive {
			selectedValue, ok := selections[variable.ID]
			if !ok {
				discardedSensitiveCount++
				continue
			}
			value = selectedValue
		}
		category := "TERRAFORM"
		if attrs.Category != nil && *attrs.Category == "env" {
			category = "ENV"
		}
		incomplete := attrs.Sensitive && strings.TrimSpace(value) == ""
		if _, err := h.a.deps.Store.CreateVariable(ctx, store.CreateVariableParams{
			ID:                  uuid.NewString(),
			VariableKey:         derefString(attrs.Key),
			VariableValue:       value,
			VariableDescription: attrs.Description,
			VariableCategory:    category,
			Sensitive:           attrs.Sensitive,
			Hcl:                 attrs.Hcl,
			Incomplete:          incomplete,
			WorkspaceID:         workspaceID,
		}); err != nil {
			return importerVariableError(err)
		}
		importedCount++
		if incomplete {
			incompleteSensitiveCount++
		}
	}

	var result strings.Builder
	if importedCount > 0 {
		result.WriteString("<li>Variables imported successfully.</li>")
	} else {
		result.WriteString("<li>No variables to import.</li>")
	}
	if incompleteSensitiveCount > 0 {
		fmt.Fprintf(&result, "<li><b>Warning:</b> Imported %d sensitive variable(s) without a value. They were marked incomplete and must be completed before a run can start.</li>", incompleteSensitiveCount)
	}
	if discardedSensitiveCount > 0 {
		fmt.Fprintf(&result, "<li>Discarded %d sensitive variable(s) during import.</li>", discardedSensitiveCount)
	}
	return result.String()
}

func importerTagError(err error) string {
	return "<li>There was an error importing the tags:" + importerEscapeHTML(err.Error()) + "</li>"
}

func (h *importerHandler) importTags(ctx context.Context, client *tfcClient, req importerWorkspaceRequest, organizationID, workspaceID string) string {
	names, err := client.getTags(ctx, req.ID)
	if err != nil {
		return importerTagError(err)
	}
	for _, rawName := range names {
		tagName := rawName
		tag, err := h.a.deps.Store.GetTagByName(ctx, store.GetTagByNameParams{
			OrganizationID: organizationID,
			Name:           &tagName,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			tag, err = h.a.deps.Store.CreateTag(ctx, store.CreateTagParams{
				ID:             uuid.NewString(),
				Name:           &tagName,
				OrganizationID: organizationID,
			})
		}
		if err != nil {
			return importerTagError(err)
		}
		if _, err := h.a.deps.Store.CreateWorkspaceTag(ctx, store.CreateWorkspaceTagParams{
			ID:          uuid.NewString(),
			TagID:       tag.ID,
			WorkspaceID: workspaceID,
		}); err != nil {
			return importerTagError(err)
		}
	}
	if len(names) > 0 {
		return "<li>Tags imported successfully.</li>"
	}
	return "<li>No tags to import.</li>"
}

func importerStateError(err error) string {
	return "<li>There was an error importing the state:" + importerEscapeHTML(err.Error()) + "</li>"
}

func importerJSONStateWarning(err error) string {
	return "<li><b>Warning:</b> The JSON state file was not available. This means you can still execute plan, apply, and destroy operations, but you will not be able to view the JSON output in the Terrakube UI. <a href='https://developer.hashicorp.com/terraform/cloud-docs/api-docs/state-versions' >This feature is accessible for workspaces utilizing Terraform v1.3.0 or later.</a> Error:" + importerEscapeHTML(err.Error()) + "</li>"
}

func (h *importerHandler) importState(ctx context.Context, client *tfcClient, req importerWorkspaceRequest, organizationID, workspaceID string, caller *string) (string, error) {
	state, err := client.getCurrentState(ctx, req.ID)
	if err != nil {
		return "", err
	}
	if state == nil {
		return "<li>No state to import.</li>", nil
	}

	emptyOutput := ""
	history, err := h.a.deps.Store.CreateHistory(ctx, store.CreateHistoryParams{
		ID:          uuid.NewString(),
		WorkspaceID: workspaceID,
		Output:      &emptyOutput,
		Serial:      1,
		Md5:         "0",
		Lineage:     "0",
		CreatedBy:   caller,
	})
	if err != nil {
		return "", err
	}

	result := ""
	output := fmt.Sprintf("https://%s/tfstate/v1/organization/%s/workspace/%s/state/%s.json",
		h.hostname, organizationID, workspaceID, history.ID)
	if err := h.a.deps.Store.UpdateHistoryOutput(ctx, store.UpdateHistoryOutputParams{ID: history.ID, Output: &output}); err != nil {
		result += importerStateError(err)
	}

	rawState, err := client.downloadState(ctx, state.HostedStateDownloadURL)
	if err != nil {
		var rateErr *importerRateLimitError
		if errors.As(err, &rateErr) {
			return "", rateErr
		}
		return result + importerStateError(err), nil
	}
	if err := h.uploadRawState(ctx, organizationID, workspaceID, history.ID, []byte(rawState)); err != nil {
		return result + importerStateError(err), nil
	}
	result += "<li>State imported successfully.</li>"

	jsonState, err := client.downloadState(ctx, state.HostedJSONStateDownloadURL)
	if err != nil {
		return result + importerJSONStateWarning(err), nil
	}
	if err := h.uploadJSONState(ctx, organizationID, workspaceID, history.ID, []byte(jsonState)); err != nil {
		return result + importerJSONStateWarning(err), nil
	}
	return result, nil
}

func (h *importerHandler) uploadRawState(ctx context.Context, organizationID, workspaceID, historyID string, data []byte) error {
	if h.a.deps.Storage == nil {
		return errors.New("storage is not configured")
	}
	layout := h.a.deps.Layout
	if err := h.a.deps.Storage.Put(ctx, layout.CurrentState(organizationID, workspaceID), bytes.NewReader(data), int64(len(data)), "application/json"); err != nil {
		return err
	}
	return h.a.deps.Storage.Put(ctx, layout.RawState(organizationID, workspaceID, historyID), bytes.NewReader(data), int64(len(data)), "application/json")
}

func (h *importerHandler) uploadJSONState(ctx context.Context, organizationID, workspaceID, historyID string, data []byte) error {
	if h.a.deps.Storage == nil {
		return errors.New("storage is not configured")
	}
	key := h.a.deps.Layout.JSONState(organizationID, workspaceID, historyID)
	return h.a.deps.Storage.Put(ctx, key, bytes.NewReader(data), int64(len(data)), "application/json")
}
