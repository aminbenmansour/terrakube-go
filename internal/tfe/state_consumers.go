package tfe

import (
	"net/http"
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// getWorkspaceStateConsumers lists the workspaces that may read this
// workspace's remote state. A globally shared workspace exposes every other
// workspace in its organization; otherwise only the ids in sharedIds are
// listed, skipping ids that no longer resolve, as upstream does.
func (a *API) getWorkspaceStateConsumers(w http.ResponseWriter, r *http.Request) {
	ws, ok := a.workspaceByID(w, r)
	if !ok {
		return
	}

	var consumers []store.Workspace
	if ws.GlobalRemoteState {
		all, err := a.deps.Store.ListWorkspacesByOrganization(r.Context(), ws.OrganizationID)
		if err != nil {
			if !a.writeStoreError(w, "list workspaces", err) {
				a.internalError(w, "list workspaces", err)
			}
			return
		}
		for _, candidate := range all {
			if candidate.ID != ws.ID {
				consumers = append(consumers, candidate)
			}
		}
	} else if ws.SharedIds != nil {
		for _, rawID := range strings.Split(*ws.SharedIds, ",") {
			id := strings.TrimSpace(rawID)
			if id == "" {
				continue
			}
			shared, err := a.deps.Store.GetWorkspace(r.Context(), id)
			if err != nil {
				a.deps.Logger.Warn("skip shared workspace for remote state consumers", "workspace_id", id, "error", err)
				continue
			}
			consumers = append(consumers, shared)
		}
	}

	tagNamesByOrg := map[string]map[string]string{}
	resources := make([]jsonapi.Resource, 0, len(consumers))
	for _, consumer := range consumers {
		tagNames, loaded := tagNamesByOrg[consumer.OrganizationID]
		if !loaded {
			var err error
			tagNames, err = a.organizationTagNames(r, consumer.OrganizationID)
			if err != nil {
				a.internalError(w, "load organization tags", err)
				return
			}
			tagNamesByOrg[consumer.OrganizationID] = tagNames
		}
		workspaceTags, err := a.deps.Store.ListWorkspaceTagsByWorkspace(r.Context(), consumer.ID)
		if err != nil {
			a.internalError(w, "load workspace tags", err)
			return
		}
		resources = append(resources, workspaceResource(consumer, workspaceTagNames(workspaceTags, tagNames)))
	}
	jsonapi.WriteCollection(w, http.StatusOK, resources, len(resources), jsonapi.Page{})
}
