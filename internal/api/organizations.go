package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/names"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type organizationAttrs struct {
	Name             *string `json:"name"`
	Description      *string `json:"description"`
	Disabled         *bool   `json:"disabled"`
	ExecutionMode    *string `json:"executionMode"`
	Icon             *string `json:"icon"`
	DefaultProjectID *string `json:"default_project_id"`
}

var organizationAttributes = map[string]bool{
	"name": true, "description": true, "disabled": true, "executionMode": true,
	"icon": true, "default_project_id": true,
}

func (a *API) listOrganizations(w http.ResponseWriter, r *http.Request) {
	q, err := parseList(r, "organization")
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Filter", err.Error())
		return
	}

	// Upstream filters the list to the caller's organizations; a token with no
	// matching group sees an empty collection, not an error. The restriction is
	// part of the query so paging and totals count only visible rows.
	var allowed []string
	if !a.callerIsOwner(r) {
		identity, _ := auth.IdentityFromContext(r.Context())
		ids, err := a.deps.Store.ListOrganizationIDsByGroupNames(r.Context(), identity.Groups)
		if err != nil {
			a.internalError(w, "list organizations", err)
			return
		}
		allowed = ids
		if allowed == nil {
			allowed = []string{}
		}
	}

	limit, offset := q.pageWindow()
	items, err := a.deps.Lists.ListOrganizations(r.Context(), []any{allowed}, q.Filter, q.Sorts, limit, offset)
	if err != nil {
		if !a.writeStoreError(w, "list organizations", err) {
			a.internalError(w, "list organizations", err)
		}
		return
	}

	var total int64
	if q.Totals {
		total, err = a.deps.Lists.CountOrganizations(r.Context(), []any{allowed}, q.Filter)
		if err != nil {
			if !a.writeStoreError(w, "count organizations", err) {
				a.internalError(w, "count organizations", err)
			}
			return
		}
	}

	ids := make([]string, 0, len(items))
	for _, org := range items {
		ids = append(ids, org.ID)
	}
	relationships, err := a.organizationRelationships(r.Context(), ids)
	if err != nil {
		a.internalError(w, "list organization relationships", err)
		return
	}

	resources := make([]jsonapi.Resource, 0, len(items))
	for _, org := range items {
		resources = append(resources, organizationResource(org, relationships[org.ID]))
	}
	jsonapi.WriteCollection(w, http.StatusOK, resources, int(total), q.page(), jsonapi.ParseFieldsets(r))
}

func (a *API) getOrganization(w http.ResponseWriter, r *http.Request) {
	org, err := a.deps.Store.GetOrganization(r.Context(), param(r, "organizationID"))
	if err != nil {
		if !a.writeStoreError(w, "get organization", err) {
			a.internalError(w, "get organization", err)
		}
		return
	}
	relationships, err := a.organizationRelationships(r.Context(), []string{org.ID})
	if err != nil {
		a.internalError(w, "list organization relationships", err)
		return
	}
	resource := organizationResource(org, relationships[org.ID])
	var included []jsonapi.Resource
	if parseInclude(r)["module"] {
		// The module import wizard reads the organization's modules this way.
		modules, err := a.deps.Store.ListModulesByOrganization(r.Context(), org.ID)
		if err != nil {
			if !a.writeStoreError(w, "list modules", err) {
				a.internalError(w, "list modules", err)
			}
			return
		}
		ids := make([]string, 0, len(modules))
		for _, module := range modules {
			versions, err := a.deps.Store.ListModuleVersions(r.Context(), module.ID)
			if err != nil {
				if !a.writeStoreError(w, "list module versions", err) {
					a.internalError(w, "list module versions", err)
				}
				return
			}
			ids = append(ids, module.ID)
			included = append(included, moduleResource(module, org.Name, versions))
		}
		resource.Relationships["module"] = jsonapi.LinkList("module", ids...)
	}
	jsonapi.Write(w, http.StatusOK, jsonapi.Document{Data: resource, Included: included}, jsonapi.ParseFieldsets(r))
}

func (a *API) createOrganization(w http.ResponseWriter, r *http.Request) {
	data, err := jsonapi.DecodeRequest(r)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", err.Error())
		return
	}
	if !requireType(w, data, "organization") {
		return
	}
	if !requireKnownAttributes(w, data, "organization", organizationAttributes) {
		return
	}

	attrs, err := jsonapi.DecodeAttributes[organizationAttrs](data)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attributes", err.Error())
		return
	}
	if attrs.Name == nil || *attrs.Name == "" {
		jsonapi.WriteUnprocessable(w, http.StatusUnprocessableEntity, "Missing Attribute", "name is required.", "name")
		return
	}
	if msg := names.ValidateOrganization(*attrs.Name); msg != "" {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attribute", msg)
		return
	}
	if !a.organizationNameFree(w, r, *attrs.Name, "") {
		return
	}

	executionMode := "remote"
	if attrs.ExecutionMode != nil && *attrs.ExecutionMode != "" {
		executionMode = *attrs.ExecutionMode
	}

	org, err := a.deps.Store.CreateOrganization(r.Context(), store.CreateOrganizationParams{
		ID:            uuid.NewString(),
		Name:          *attrs.Name,
		Description:   attrs.Description,
		Disabled:      boolValue(attrs.Disabled, false),
		ExecutionMode: executionMode,
		Icon:          attrs.Icon,
	})
	if err != nil {
		if !a.writeStoreError(w, "create organization", err) {
			a.internalError(w, "create organization", err)
		}
		return
	}

	resource, err := a.organizationResourceFor(r.Context(), org)
	if err != nil {
		a.internalError(w, "list organization relationships", err)
		return
	}
	jsonapi.WriteResource(w, http.StatusCreated, resource, jsonapi.ParseFieldsets(r))
}

func (a *API) updateOrganization(w http.ResponseWriter, r *http.Request) {
	org, err := a.deps.Store.GetOrganization(r.Context(), param(r, "organizationID"))
	if err != nil {
		if !a.writeStoreError(w, "get organization", err) {
			a.internalError(w, "get organization", err)
		}
		return
	}

	data, err := jsonapi.DecodeRequest(r)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", err.Error())
		return
	}
	if !requireType(w, data, "organization") {
		return
	}
	if !requireKnownAttributes(w, data, "organization", organizationAttributes) {
		return
	}

	attrs, err := jsonapi.DecodeAttributes[organizationAttrs](data)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attributes", err.Error())
		return
	}

	name := org.Name
	if jsonapi.HasAttribute(data, "name") {
		if attrs.Name == nil || *attrs.Name == "" {
			jsonapi.WriteUnprocessable(w, http.StatusUnprocessableEntity, "Invalid Attribute", "name must not be empty.", "name")
			return
		}
		if msg := names.ValidateOrganization(*attrs.Name); msg != "" {
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attribute", msg)
			return
		}
		if !a.organizationNameFree(w, r, *attrs.Name, org.ID) {
			return
		}
		name = *attrs.Name
	}
	description := org.Description
	if jsonapi.HasAttribute(data, "description") {
		description = attrs.Description
	}
	disabled := org.Disabled
	if jsonapi.HasAttribute(data, "disabled") {
		disabled = boolValue(attrs.Disabled, org.Disabled)
	}
	executionMode := org.ExecutionMode
	if jsonapi.HasAttribute(data, "executionMode") && attrs.ExecutionMode != nil && *attrs.ExecutionMode != "" {
		executionMode = *attrs.ExecutionMode
	}
	icon := org.Icon
	if jsonapi.HasAttribute(data, "icon") {
		icon = attrs.Icon
	}
	defaultProjectID := org.DefaultProjectID
	if jsonapi.HasAttribute(data, "default_project_id") {
		if attrs.DefaultProjectID == nil || *attrs.DefaultProjectID == "" {
			defaultProjectID = nil
		} else {
			if _, err := uuid.Parse(*attrs.DefaultProjectID); err != nil {
				jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attribute", "The provided default project id is not valid.")
				return
			}
			project, err := a.deps.Store.GetProject(r.Context(), *attrs.DefaultProjectID)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attribute", "The provided default project id is not valid.")
					return
				}
				if !a.writeStoreError(w, "get default project", err) {
					a.internalError(w, "get default project", err)
				}
				return
			}
			if project.OrganizationID != org.ID {
				jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attribute", "The provided default project id is not valid for this organization.")
				return
			}
			defaultProjectID = attrs.DefaultProjectID
		}
	}

	updated, err := a.deps.Store.UpdateOrganization(r.Context(), store.UpdateOrganizationParams{
		ID:               org.ID,
		Name:             name,
		Description:      description,
		Disabled:         disabled,
		ExecutionMode:    executionMode,
		Icon:             icon,
		DefaultProjectID: defaultProjectID,
	})
	if err != nil {
		if !a.writeStoreError(w, "update organization", err) {
			a.internalError(w, "update organization", err)
		}
		return
	}

	// Upstream assigns every workspace of the organization that has no project,
	// or a different one, to the new default.
	if defaultProjectID != nil {
		if err := a.deps.Store.MigrateWorkspaceProject(r.Context(), store.MigrateWorkspaceProjectParams{
			OrganizationID: org.ID,
			ProjectID:      defaultProjectID,
		}); err != nil {
			a.internalError(w, "migrate workspaces to the default project", err)
			return
		}
	}

	resource, err := a.organizationResourceFor(r.Context(), updated)
	if err != nil {
		a.internalError(w, "list organization relationships", err)
		return
	}
	jsonapi.WriteResource(w, http.StatusOK, resource, jsonapi.ParseFieldsets(r))
}

func (a *API) deleteOrganization(w http.ResponseWriter, r *http.Request) {
	id := param(r, "organizationID")
	if _, err := a.deps.Store.GetOrganization(r.Context(), id); err != nil {
		if !a.writeStoreError(w, "get organization", err) {
			a.internalError(w, "get organization", err)
		}
		return
	}
	if err := a.deps.Store.DeleteOrganization(r.Context(), id); err != nil {
		if !a.writeStoreError(w, "delete organization", err) {
			a.internalError(w, "delete organization", err)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// organizationNameFree reports whether name is unused, ignoring case, so that
// "Acme" and "acme" cannot both exist. excludeID leaves the row being renamed
// out of the check; an empty excludeID checks the whole table.
func (a *API) organizationNameFree(w http.ResponseWriter, r *http.Request, name, excludeID string) bool {
	var taken bool
	var err error
	if excludeID == "" {
		taken, err = a.deps.Store.OrganizationNameTaken(r.Context(), name)
	} else {
		taken, err = a.deps.Store.OrganizationNameTakenByOther(r.Context(), store.OrganizationNameTakenByOtherParams{Name: name, ID: excludeID})
	}
	if err != nil {
		a.internalError(w, "check organization name", err)
		return false
	}
	if taken {
		jsonapi.WriteError(w, http.StatusConflict, "Conflict", "An organization named "+name+" already exists.")
		return false
	}
	return true
}

// organizationRelationships reads the id list of every relationship Elide
// emits on the organization, keyed by organization id.
func (a *API) organizationRelationships(ctx context.Context, ids []string) (map[string]store.ListOrganizationRelationshipIDsRow, error) {
	relationships := make(map[string]store.ListOrganizationRelationshipIDsRow, len(ids))
	if len(ids) == 0 {
		return relationships, nil
	}
	rows, err := a.deps.Store.ListOrganizationRelationshipIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		relationships[row.OrganizationID] = row
	}
	return relationships, nil
}

// organizationResourceFor loads and attaches one organization's relationship
// lists, for a single-resource response.
func (a *API) organizationResourceFor(ctx context.Context, o store.Organization) (jsonapi.Resource, error) {
	relationships, err := a.organizationRelationships(ctx, []string{o.ID})
	if err != nil {
		return jsonapi.Resource{}, err
	}
	return organizationResource(o, relationships[o.ID]), nil
}

// organizationResource matches the resource a live 2.34.3 returns: every
// to-many relationship carries its id list, even in the collection
// (docs/upstream/rest/organization-list.json).
func organizationResource(o store.Organization, rel store.ListOrganizationRelationshipIDsRow) jsonapi.Resource {
	return jsonapi.Resource{
		Type: "organization",
		ID:   o.ID,
		Relationships: map[string]jsonapi.Relationship{
			"agent":                     jsonapi.LinkList("agent", rel.Agent...),
			"collection":                jsonapi.LinkList("collection", rel.Collection...),
			"globalvar":                 jsonapi.LinkList("globalvar", rel.Globalvar...),
			"job":                       jsonapi.LinkList("job", rel.Job...),
			"module":                    jsonapi.LinkList("module", rel.Module...),
			"notificationConfiguration": jsonapi.LinkList("notification_configuration", rel.NotificationConfiguration...),
			"policyExemption":           jsonapi.LinkList("policy_exemption", rel.PolicyExemption...),
			"policySet":                 jsonapi.LinkList("policy_set", rel.PolicySet...),
			"project":                   jsonapi.LinkList("project", rel.Project...),
			"provider":                  jsonapi.LinkList("provider", rel.Provider...),
			"ssh":                       jsonapi.LinkList("ssh", rel.Ssh...),
			"tag":                       jsonapi.LinkList("tag", rel.Tag...),
			"team":                      jsonapi.LinkList("team", rel.Team...),
			"template":                  jsonapi.LinkList("template", rel.Template...),
			"vcs":                       jsonapi.LinkList("vcs", rel.Vcs...),
			"workspace":                 jsonapi.LinkList("workspace", rel.Workspace...),
		},
		Attributes: map[string]any{
			"name":               o.Name,
			"description":        o.Description,
			"disabled":           o.Disabled,
			"executionMode":      o.ExecutionMode,
			"icon":               o.Icon,
			"default_project_id": o.DefaultProjectID,
		},
	}
}
