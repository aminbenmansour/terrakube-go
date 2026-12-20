// Package tfe implements the Terraform/OpenTofu TFE v2 API surface at
// /remote/tfe/v2. Upstream Terrakube serves this through RemoteTfeController;
// the JSON:API shapes here mirror that controller and its model classes.
package tfe

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

// JobQueue publishes created runs to the executor.
type JobQueue interface {
	EnqueueJob(ctx context.Context, jobID int64, agentID *string) (string, error)
}

// Deps are the collaborators the TFE API needs.
type Deps struct {
	Store              store.Querier
	Storage            storage.Backend
	Queue              JobQueue
	Layout             tfstate.Layout
	Logger             *slog.Logger
	PublicURL          string
	AuthToken          string
	UploadTicketSecret string
	LogTokenSecret     string
	InternalAuth       *internalauth.Validator
	// Verifiers authenticate user tokens (Dex, personal and team tokens) for
	// the policy-check routes, which the UI calls with the caller's own token.
	Verifiers      []internalauth.Verifier
	AdminGroup     string
	DexClientID    string
	DexIssuerURL   string
	TerraformLogin bool
}

// API holds the TFE handlers.
type API struct {
	deps Deps
}

// New builds the /remote/tfe/v2 router.
func New(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}

	var shared bool
	deps.UploadTicketSecret, shared = capabilitySecret(deps.UploadTicketSecret, deps.AuthToken)
	if !shared {
		deps.Logger.Error("no shared capability secret: set TERRAKUBE_UPLOAD_TICKET_SECRET or TERRAKUBE_AUTH_TOKEN, or upload tickets and log URLs minted by one replica will be rejected by another")
	}
	if deps.LogTokenSecret == "" {
		deps.LogTokenSecret = deps.UploadTicketSecret
	}

	a := &API{deps: deps}
	r := chi.NewRouter()

	// Upstream's ping handler has no Principal and intentionally returns 404
	// with TFP headers; go-tfe uses the headers to learn the API version.
	r.Get("/ping", a.ping)

	// Configuration uploads authenticate with a short-lived signed ticket, not
	// the bearer token, matching the upstream upload URL. The download endpoint
	// is also unauthenticated upstream because the executor fetches it.
	r.Put("/configuration-versions/{configurationID}", a.uploadConfigurationVersion)
	r.Get("/configuration-versions/{configurationID}/terraformContent.tar.gz", a.downloadConfigurationVersion)

	// Log read URLs are capabilities: the CLI follows log-read-url without an
	// Authorization header, exactly like the upstream encrypted plan-id token.
	r.Get("/plans/logs/{planID}/{logToken}", a.getPlanLogs)
	r.Get("/applies/logs/{applyID}/{logToken}", a.getApplyLogs)

	r.Group(func(r chi.Router) {
		r.Use(a.authenticate)

		r.Get("/organizations/{organizationName}", a.getOrganization)
		r.Get("/organizations/{organizationName}/entitlement-set", a.getEntitlementSet)
		r.Get("/organizations/{organizationName}/capacity", a.getCapacity)

		r.Get("/organizations/{organizationName}/workspaces", a.listWorkspaces)
		r.Post("/organizations/{organizationName}/workspaces", a.createWorkspace)
		r.Get("/organizations/{organizationName}/workspaces/{workspaceName}", a.getWorkspace)
		r.Patch("/workspaces/{workspaceID}", a.updateWorkspace)
		r.Post("/workspaces/{workspaceID}/actions/lock", a.lockWorkspace)
		r.Post("/workspaces/{workspaceID}/actions/unlock", a.unlockWorkspace)
		r.Get("/workspaces/{workspaceID}/relationships/remote-state-consumers", a.getWorkspaceStateConsumers)
		r.Get("/workspaces/{workspaceID}/tag-bindings", a.listTagBindings)
		r.Patch("/workspaces/{workspaceID}/tag-bindings", a.updateTagBindings)
		r.Post("/workspaces/{workspaceID}/relationships/tags", a.updateWorkspaceTags)

		r.Post("/workspaces/{workspaceID}/state-versions", a.createStateVersion)
		r.Get("/state-versions/{historyID}", a.getStateVersion)
		r.Get("/workspaces/{workspaceID}/current-state-version", a.getCurrentStateVersion)
		r.Get("/workspaces/{workspaceID}/current-state-version-outputs", a.getCurrentStateVersionOutputs)
		r.Get("/state-version-outputs/{outputID}", a.getStateVersionOutput)

		r.Post("/workspaces/{workspaceID}/configuration-versions", a.createConfigurationVersion)
		r.Get("/configuration-versions/{configurationID}", a.getConfigurationVersion)

		r.Post("/runs", a.createRun)
		r.Get("/runs/{runID}", a.getRun)
		r.Get("/runs/{runID}/run-events", a.getRunEvents)
		r.Post("/runs/{runID}/actions/apply", a.applyRun)
		r.Post("/runs/{runID}/actions/discard", a.discardRun)
		r.Get("/workspaces/{workspaceID}/runs", a.listWorkspaceRuns)
		r.Get("/organizations/{organizationName}/runs/queue", a.getRunQueue)
		r.Get("/plans/{planID}", a.getPlan)
		r.Get("/applies/{applyID}", a.getApply)

		r.Get("/organizations/{organizationName}/projects", a.listProjects)
		r.Post("/organizations/{organizationName}/projects", a.createProject)
	})

	// The UI reads and overrides policy checks with the signed-in user's token,
	// as upstream's RemoteTfeController does, so these routes accept user
	// tokens and do their own workspace authorization.
	r.Group(func(r chi.Router) {
		r.Use(a.authenticatePolicy)
		r.Get("/runs/{runID}/policy-checks", a.getRunPolicyChecks)
		r.Get("/policy-checks/{checkID}", a.getPolicyCheck)
		r.Get("/policy-checks/{checkID}/output", a.getPolicyCheckOutput)
		r.Post("/policy-checks/{checkID}/actions/override", a.overridePolicyCheck)
	})

	return r
}

// capabilitySecret picks the key that signs configuration upload tickets and
// log-read URLs. The second result is false when no shared secret is
// configured: the process then invents its own key, and another replica cannot
// verify what this one signed.
func capabilitySecret(configured, authToken string) (string, bool) {
	if configured != "" {
		return configured, true
	}
	if authToken != "" {
		return authToken, true
	}
	return uuid.NewString(), false
}

func (a *API) authenticate(next http.Handler) http.Handler {
	return a.authenticateWith(next, false)
}

// authenticatePolicy additionally accepts the caller's own token, which is
// what the UI sends to the policy-check routes.
func (a *API) authenticatePolicy(next http.Handler) http.Handler {
	return a.authenticateWith(next, true)
}

func (a *API) authenticateWith(next http.Handler, allowUsers bool) http.Handler {
	if a.deps.AuthToken == "" && a.deps.InternalAuth == nil && !(allowUsers && len(a.deps.Verifiers) > 0) {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := internalauth.ExtractToken(r.Header.Get("Authorization"))
		if raw == "" {
			a.unauthorized(w)
			return
		}

		if a.deps.AuthToken != "" &&
			subtle.ConstantTimeCompare([]byte(raw), []byte(a.deps.AuthToken)) == 1 {
			next.ServeHTTP(w, r)
			return
		}

		if a.deps.InternalAuth != nil {
			claims, err := a.deps.InternalAuth.Parse(raw)
			if err == nil && internalauth.Classify(claims) != internalauth.TypeNotInternal {
				if internalauth.Classify(claims) == internalauth.TypeWorkspaceExecutor &&
					tfstate.ValidateActiveStep(r.Context(), a.deps.Store, claims) != nil {
					a.unauthorized(w)
					return
				}
				next.ServeHTTP(w, r.WithContext(internalauth.WithClaims(r.Context(), claims)))
				return
			}
		}

		if allowUsers && len(a.deps.Verifiers) > 0 {
			if identity, ok := internalauth.Authenticate(r.Context(), r.Header.Get("Authorization"), "", a.deps.Verifiers...); ok {
				next.ServeHTTP(w, r.WithContext(internalauth.WithIdentity(r.Context(), identity)))
				return
			}
		}

		a.unauthorized(w)
	})
}

func (a *API) unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	jsonapi.WriteError(w, http.StatusUnauthorized, "Unauthorized", "A valid bearer token is required.")
}

func (a *API) internalError(w http.ResponseWriter, operation string, err error) {
	a.deps.Logger.Error("tfe request failed", "operation", operation, "error", err)
	jsonapi.WriteError(w, http.StatusInternalServerError, "Internal Server Error", "The request could not be completed.")
}

// writeStoreError maps the common store errors onto TFE responses. It returns
// false when the caller should fall back to a generic 500.
func (a *API) writeStoreError(w http.ResponseWriter, operation string, err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "The requested resource does not exist.")
		return true
	}
	return false
}

func (a *API) organizationByName(w http.ResponseWriter, r *http.Request) (store.Organization, bool) {
	org, err := a.deps.Store.GetOrganizationByName(r.Context(), chi.URLParam(r, "organizationName"))
	if err != nil {
		if !a.writeStoreError(w, "get organization", err) {
			a.internalError(w, "get organization", err)
		}
		return store.Organization{}, false
	}
	if !a.authorizeScope(w, r, org.ID, "") {
		return store.Organization{}, false
	}
	return org, true
}

func (a *API) workspaceByID(w http.ResponseWriter, r *http.Request) (store.Workspace, bool) {
	ws, err := a.deps.Store.GetWorkspace(r.Context(), chi.URLParam(r, "workspaceID"))
	if err != nil {
		if !a.writeStoreError(w, "get workspace", err) {
			a.internalError(w, "get workspace", err)
		}
		return store.Workspace{}, false
	}
	if !a.authorizeScope(w, r, ws.OrganizationID, ws.ID) {
		return store.Workspace{}, false
	}
	return ws, true
}

// runnerClaims returns the claims of a workspace-scoped runner token. Service
// tokens and user tokens are not confined to one workspace.
func runnerClaims(r *http.Request) (*internalauth.Claims, bool) {
	claims, ok := internalauth.ClaimsFromContext(r.Context())
	if !ok || internalauth.Classify(claims) != internalauth.TypeWorkspaceExecutor {
		return nil, false
	}
	return claims, true
}

// authorizeScope confines a runner token to its own organization and workspace.
func (a *API) authorizeScope(w http.ResponseWriter, r *http.Request, organizationID, workspaceID string) bool {
	claims, scoped := runnerClaims(r)
	if !scoped {
		return true
	}
	if organizationID != "" && !strings.EqualFold(claims.OrganizationID, organizationID) ||
		workspaceID != "" && !strings.EqualFold(claims.WorkspaceID, workspaceID) {
		jsonapi.WriteError(w, http.StatusForbidden, "Forbidden", "The token is not scoped to this resource.")
		return false
	}
	return true
}
