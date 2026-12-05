// Package execution serves the executor-facing endpoints upstream mounts
// outside /api/v1: the resolved-version callback and the capability document.
package execution

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// Deps are the collaborators these endpoints need.
type Deps struct {
	Store        store.Querier
	Logger       *slog.Logger
	AuthToken    string
	InternalAuth *internalauth.Validator
	Verifiers    []internalauth.Verifier
}

type handler struct {
	deps Deps
}

// NewCapabilities builds /execution/v1. Upstream advertises that the API
// understands job variables, which its executor reads before dispatching.
func NewCapabilities(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	h := &handler{deps: deps}
	r := chi.NewRouter()
	r.Use(h.authenticate)
	r.Get("/capabilities", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"jobVariables": true})
	})
	return r
}

// NewVersion builds /version/v1, where the executor reports the concrete
// Terraform/OpenTofu version it resolved for a job.
func NewVersion(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	h := &handler{deps: deps}
	r := chi.NewRouter()
	r.Use(h.authenticate)
	r.Use(h.requireExecutorService)
	r.Put("/organization/{organizationID}/job/{jobID}", h.pinVersion)
	return r
}

// sharedTokenKey marks a request authenticated with the shared development
// token, which acts as the instance owner everywhere else.
type sharedTokenKey struct{}

func (h *handler) authenticate(next http.Handler) http.Handler {
	if h.deps.AuthToken == "" && h.deps.InternalAuth == nil && len(h.deps.Verifiers) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := internalauth.ExtractToken(r.Header.Get("Authorization"))
		if raw == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if h.deps.AuthToken != "" && subtle.ConstantTimeCompare([]byte(raw), []byte(h.deps.AuthToken)) == 1 {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sharedTokenKey{}, true)))
			return
		}
		if h.deps.InternalAuth != nil {
			if claims, err := h.deps.InternalAuth.Parse(raw); err == nil {
				next.ServeHTTP(w, r.WithContext(internalauth.WithClaims(r.Context(), claims)))
				return
			}
		}
		if len(h.deps.Verifiers) > 0 {
			if identity, ok := internalauth.Authenticate(r.Context(), r.Header.Get("Authorization"), "", h.deps.Verifiers...); ok {
				next.ServeHTTP(w, r.WithContext(internalauth.WithIdentity(r.Context(), identity)))
				return
			}
		}
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
}

// requireExecutorService matches upstream's InternalTokenType.EXECUTOR_SERVICE
// check: the step-runner token is exposed to user scripts, so it may not pin.
func (h *handler) requireExecutorService(next http.Handler) http.Handler {
	if h.deps.AuthToken == "" && h.deps.InternalAuth == nil && len(h.deps.Verifiers) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if shared, _ := r.Context().Value(sharedTokenKey{}).(bool); shared {
			next.ServeHTTP(w, r)
			return
		}
		if claims, ok := internalauth.ClaimsFromContext(r.Context()); ok &&
			internalauth.Classify(claims) == internalauth.TypeExecutorService {
			next.ServeHTTP(w, r)
			return
		}
		http.Error(w, "forbidden", http.StatusForbidden)
	})
}

// versionPattern is upstream's VERSION: a plain version number, because it
// ends up in download URLs and file paths.
var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

// activeStatuses mirror upstream's ActiveStepTokenValidator.isTerminalStatus:
// unknown statuses count as finished, so a typo cannot extend a job's life.
var activeStatuses = map[string]bool{
	"running": true, "queue": true, "pending": true,
	"waitingapproval": true, "approved": true,
}

func (h *handler) pinVersion(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Version string `json:"version"`
	}
	body := http.MaxBytesReader(w, r.Body, 4096)
	if err := json.NewDecoder(body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest,
			map[string]string{"error": "version must be a version number such as 1.9.5"})
		return
	}
	version := strings.TrimSpace(request.Version)
	if len(version) > 64 || !versionPattern.MatchString(version) {
		writeJSON(w, http.StatusBadRequest,
			map[string]string{"error": "version must be a version number such as 1.9.5"})
		return
	}

	jobID, err := strconv.ParseInt(chi.URLParam(r, "jobID"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	organizationID := chi.URLParam(r, "organizationID")
	job, err := h.deps.Store.GetJob(r.Context(), jobID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && job.OrganizationID != organizationID) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		h.deps.Logger.Error("pin resolved version: load job", "job_id", jobID, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !activeStatuses[strings.ToLower(job.Status)] {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "Cannot pin a version on a job that is " + job.Status,
		})
		return
	}

	rows, err := h.deps.Store.PinJobResolvedVersion(r.Context(), store.PinJobResolvedVersionParams{
		ID: job.ID, OrganizationID: organizationID, ResolvedTerraformVersion: &version,
	})
	if err != nil {
		h.deps.Logger.Error("pin resolved version", "job_id", jobID, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if rows == 1 {
		writeJSON(w, http.StatusOK, map[string]string{"version": version})
		return
	}
	// Either a different version won the race or the job finished since the
	// read above; report whichever is true now, as upstream does.
	current, err := h.deps.Store.GetJob(r.Context(), jobID)
	if err != nil || current.ResolvedTerraformVersion == nil || *current.ResolvedTerraformVersion == "" {
		status := job.Status
		if err == nil {
			status = current.Status
		}
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "Cannot pin a version on a job that is " + status,
		})
		return
	}
	writeJSON(w, http.StatusConflict, map[string]string{"version": *current.ResolvedTerraformVersion})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
