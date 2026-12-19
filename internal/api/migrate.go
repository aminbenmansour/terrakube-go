package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/rbac"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const migrateFailureBody = `{"status":"error","message":"Migration failed. Workspace may be locked, deleted, or target organization invalid."}`

// NewMigrate builds the root /migrate/v1 router upstream mounts for moving a
// workspace to another organization.
func NewMigrate(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	a := &API{deps: deps}
	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.Use(httpapi.LimitBody(jsonapi.MaxBodyBytes))
	r.Use(a.authenticate)
	r.Post("/workspace/{workspaceId}/moveTo/{organizationId}", a.migrateWorkspace)
	return r
}

func (a *API) migrateWorkspace(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "workspaceId")
	organizationID := chi.URLParam(r, "organizationId")
	allowed, err := a.hasMigrationPermission(r, workspaceID, organizationID)
	if err != nil {
		a.internalError(w, "resolve workspace migration access", err)
		return
	}
	if !allowed {
		writePermissionDenied(w, r.Method)
		return
	}
	moved, err := a.moveWorkspace(r.Context(), workspaceID, organizationID, callerEmail(r))
	if err != nil {
		a.internalError(w, "migrate workspace", err)
		return
	}
	if !moved {
		writeMigrateJSON(w, http.StatusBadRequest, migrateFailureBody)
		return
	}
	writeMigrateJSON(w, http.StatusOK, `{"status":"success"}`)
}

func writeMigrateJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

// hasMigrationPermission mirrors upstream's MigrateAccessService: the instance
// owner may migrate anything, otherwise the caller must manage both the source
// workspace and the target organization.
func (a *API) hasMigrationPermission(r *http.Request, workspaceID, organizationID string) (bool, error) {
	if a.callerIsOwner(r) {
		return true, nil
	}
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return false, nil
	}
	orgUUID, err := uuid.Parse(organizationID)
	if err != nil {
		return false, nil
	}
	identity, ok := auth.IdentityFromContext(r.Context())
	if !ok || len(identity.Groups) == 0 {
		return false, nil
	}
	groups := identity.Groups

	ws, err := a.deps.Store.GetWorkspace(r.Context(), wsUUID.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if ws.Deleted {
		return false, nil
	}
	allowed, err := a.canManageSourceWorkspace(r.Context(), ws, groups)
	if err != nil || !allowed {
		return false, err
	}

	targetOrg, err := a.deps.Store.GetOrganization(r.Context(), orgUUID.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if targetOrg.Disabled {
		return false, nil
	}
	teams, err := a.deps.Store.ListTeamsByOrganizationAndNames(r.Context(), store.ListTeamsByOrganizationAndNamesParams{
		OrganizationID: targetOrg.ID,
		Names:          groups,
	})
	if err != nil {
		return false, err
	}
	for _, team := range teams {
		if rbac.CanManageWorkspace(rbac.FlagsFromTeam(team)) {
			return true, nil
		}
	}
	return false, nil
}

func (a *API) canManageSourceWorkspace(ctx context.Context, ws store.Workspace, groups []string) (bool, error) {
	teams, err := a.deps.Store.ListTeamsByOrganizationAndNames(ctx, store.ListTeamsByOrganizationAndNamesParams{
		OrganizationID: ws.OrganizationID,
		Names:          groups,
	})
	if err != nil {
		return false, err
	}
	for _, team := range teams {
		if rbac.CanManageWorkspace(rbac.FlagsFromTeam(team)) {
			return true, nil
		}
	}

	accessRows, err := a.deps.Store.ListAccessByWorkspaceAndNames(ctx, store.ListAccessByWorkspaceAndNamesParams{
		WorkspaceID: ws.ID,
		Names:       groups,
	})
	if err != nil {
		return false, err
	}
	for _, row := range accessRows {
		if rbac.CanManageWorkspace(rbac.FlagsFromAccess(row)) {
			return true, nil
		}
	}

	if ws.ProjectID != nil && *ws.ProjectID != "" {
		projectRows, err := a.deps.Store.ListProjectAccessByProjectAndNames(ctx, store.ListProjectAccessByProjectAndNamesParams{
			ProjectID: *ws.ProjectID,
			Names:     groups,
		})
		if err != nil {
			return false, err
		}
		for _, row := range projectRows {
			if rbac.CanManageWorkspace(rbac.FlagsFromProjectAccess(row)) {
				return true, nil
			}
		}
	}
	return false, nil
}

// moveWorkspace mirrors upstream's MigrateService: check the workspace and
// target organization, rewrite the workspace, its live jobs and history URLs,
// then copy the storage folders. Storage errors are logged and do not fail the
// database migration, as upstream catches them and returns success.
func (a *API) moveWorkspace(ctx context.Context, workspaceID, organizationID string, updatedBy *string) (bool, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return false, err
	}
	orgUUID, err := uuid.Parse(organizationID)
	if err != nil {
		return false, err
	}
	wsID := wsUUID.String()
	targetOrgID := orgUUID.String()

	ws, err := a.deps.Store.GetWorkspace(ctx, wsID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if strings.EqualFold(ws.OrganizationID, targetOrgID) || ws.Locked || ws.Deleted {
		return false, nil
	}
	targetOrg, err := a.deps.Store.GetOrganization(ctx, targetOrgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if targetOrg.Disabled {
		return false, nil
	}

	sourceOrgID := ws.OrganizationID
	if _, err := a.deps.Store.MigrateWorkspace(ctx, store.MigrateWorkspaceParams{
		WorkspaceID:          wsID,
		SourceOrganizationID: sourceOrgID,
		TargetOrganizationID: targetOrg.ID,
		UpdatedBy:            updatedBy,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	a.moveWorkspaceStorage(ctx, sourceOrgID, wsID, targetOrg.ID)
	return true, nil
}

func (a *API) moveWorkspaceStorage(ctx context.Context, sourceOrgID, workspaceID, targetOrgID string) {
	mover, ok := a.deps.Storage.(storage.PrefixMover)
	if !ok {
		if a.deps.Storage != nil {
			a.deps.Logger.Warn("storage backend does not support workspace migration", "workspace_id", workspaceID)
		}
		return
	}
	for _, move := range a.deps.Layout.MigrationPrefixes(sourceOrgID, workspaceID, targetOrgID) {
		if err := mover.MovePrefix(ctx, move.Source, move.Target); err != nil {
			a.deps.Logger.Warn("workspace storage migration failed",
				"workspace_id", workspaceID, "source", move.Source, "target", move.Target, "error", err)
		}
	}
}
