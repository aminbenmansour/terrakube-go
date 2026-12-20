package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/reconciliation"
)

// ReconciliationService reports and applies stuck-job transitions. It mirrors
// upstream's JobReconciliationService.
type ReconciliationService interface {
	Report(ctx context.Context) ([]reconciliation.ReconciliationResult, error)
	Reconcile(ctx context.Context, jobID int64, dryRun bool) (reconciliation.ReconciliationResult, error)
}

type reconciliationApplyRequest struct {
	Confirm bool    `json:"confirm"`
	JobIDs  []int64 `json:"jobIds"`
}

// NewReconciliation builds the root /admin/v1/scheduler/reconciliation router
// upstream's SchedulerReconciliationController serves.
func NewReconciliation(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	a := &API{deps: deps}
	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.Use(httpapi.LimitBody(jsonapi.MaxBodyBytes))
	r.Use(a.authenticateReconciliation)
	r.Get("/", a.reconciliationReport)
	r.Post("/", a.reconciliationApply)
	return r
}

// authenticateReconciliation admits upstream's scheduler admin: the executor
// service token, or a user whose effective groups contain the instance owner.
// Other internal tokens, including workspace runners and the registry, are
// denied; an invalid or missing token is unauthorized.
func (a *API) authenticateReconciliation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := auth.ExtractToken(r.Header.Get("Authorization"))
		if raw == "" {
			writeReconciliationUnauthorized(w)
			return
		}
		if a.deps.InternalAuth != nil {
			if claims, err := a.deps.InternalAuth.Parse(raw); err == nil {
				switch auth.Classify(claims) {
				case auth.TypeExecutorService:
					next.ServeHTTP(w, r.WithContext(auth.WithClaims(r.Context(), claims)))
					return
				case auth.TypeNotInternal:
				default:
					writePermissionDenied(w, r.Method)
					return
				}
			}
		}
		identity, ok := auth.Authenticate(r.Context(), r.Header.Get("Authorization"), a.deps.AuthToken, a.deps.Verifiers...)
		if !ok {
			writeReconciliationUnauthorized(w)
			return
		}
		if !a.isInstanceOwner(identity) {
			writePermissionDenied(w, r.Method)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithIdentity(r.Context(), identity)))
	})
}

func writeReconciliationUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	jsonapi.WriteError(w, http.StatusUnauthorized, "Unauthorized", "A valid bearer token is required.")
}

func writeReconciliationJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (a *API) reconciliationReport(w http.ResponseWriter, r *http.Request) {
	results, err := a.deps.Reconciliation.Report(r.Context())
	if err != nil {
		a.internalError(w, "scheduler reconciliation report", err)
		return
	}
	if results == nil {
		results = []reconciliation.ReconciliationResult{}
	}
	writeReconciliationJSON(w, http.StatusOK, results)
}

func (a *API) reconciliationApply(w http.ResponseWriter, r *http.Request) {
	var request reconciliationApplyRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Bad Request", "The request body is not valid JSON.")
		return
	}
	if !request.Confirm {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	report, err := a.deps.Reconciliation.Report(r.Context())
	if err != nil {
		a.internalError(w, "scheduler reconciliation report", err)
		return
	}
	applied := make([]reconciliation.ReconciliationResult, 0)
	for _, candidate := range report {
		if request.JobIDs != nil && !slices.Contains(request.JobIDs, candidate.JobID) {
			continue
		}
		if candidate.DerivedOutcome == nil || !candidate.DerivedOutcome.IsTerminalTransition() {
			continue
		}
		result, err := a.deps.Reconciliation.Reconcile(r.Context(), candidate.JobID, false)
		if err != nil {
			a.internalError(w, "apply scheduler reconciliation", err)
			return
		}
		applied = append(applied, result)
	}
	writeReconciliationJSON(w, http.StatusOK, applied)
}
