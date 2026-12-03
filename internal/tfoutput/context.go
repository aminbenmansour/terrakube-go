package tfoutput

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// The executor writes policy evaluations straight to the database instead of
// posting a context document, so GET /context/v1/{jobId} is derived from the
// stored evaluation rather than from an object in storage. The UI reads the
// same fields upstream's context document carries, which is what the approval
// dialog and the run page use to decide whether a run can be approved.

type policyEvaluationContext struct {
	JobID                   int64  `json:"jobId"`
	StepID                  string `json:"stepId"`
	Status                  string `json:"status"`
	PassedRules             int32  `json:"passedRules"`
	WarningRules            int32  `json:"warningRules"`
	SoftMandatoryViolations int32  `json:"softMandatoryViolations"`
	HardMandatoryViolations int32  `json:"hardMandatoryViolations"`
	ShadowHardViolations    int32  `json:"shadowHardViolations"`
	ShadowSoftViolations    int32  `json:"shadowSoftViolations"`
}

type structuredOutputStatus struct {
	State string `json:"state"`
}

type jobContextResponse struct {
	PolicyEvaluation       *policyEvaluationContext `json:"policyEvaluation,omitempty"`
	StructuredOutputStatus *structuredOutputStatus  `json:"structuredOutputStatus,omitempty"`
}

// NewContext builds the /context/v1 router. It shares the log endpoints' auth
// and job-access rules, because upstream serves both from JobLogAccessService.
func NewContext(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	h := &Handler{deps: deps}
	r := chi.NewRouter()
	r.Use(h.authenticate)
	r.Get("/{jobID}", h.getContext)
	return r
}

func (h *Handler) getContext(w http.ResponseWriter, r *http.Request) {
	jobID, err := strconv.ParseInt(chi.URLParam(r, "jobID"), 10, 64)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	job, err := h.deps.Store.GetJob(r.Context(), jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		h.deps.Logger.Error("load job for context", "job_id", jobID, "error", err)
		h.writeContextUnavailable(w)
		return
	}
	if claims, ok := internalauth.ClaimsFromContext(r.Context()); ok {
		if !internalMayRead(claims, job) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	} else if identity, ok := internalauth.IdentityFromContext(r.Context()); ok {
		allowed, err := h.userMayRead(r.Context(), identity, job)
		if err != nil {
			h.deps.Logger.Error("resolve context access", "job_id", job.ID, "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if !allowed {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	}

	evaluations, err := h.deps.Store.ListPolicyEvaluationsByJob(r.Context(), job.ID)
	if err != nil {
		h.deps.Logger.Error("list policy evaluations for context", "job_id", job.ID, "error", err)
		h.writeContextUnavailable(w)
		return
	}

	response := jobContextResponse{}
	if len(evaluations) > 0 {
		latest := evaluations[len(evaluations)-1]
		response.PolicyEvaluation = &policyEvaluationContext{
			JobID:                   latest.JobID,
			StepID:                  latest.StepID,
			Status:                  latest.Status,
			PassedRules:             latest.PassedRules,
			WarningRules:            latest.WarningRules,
			SoftMandatoryViolations: latest.SoftMandatoryViolations,
			HardMandatoryViolations: latest.HardMandatoryViolations,
			ShadowHardViolations:    latest.ShadowHardViolations,
			ShadowSoftViolations:    latest.ShadowSoftViolations,
		}
	} else {
		// Nothing persisted yet is distinct from an empty plan, as upstream's
		// PENDING body says.
		response.StructuredOutputStatus = &structuredOutputStatus{State: "PENDING"}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.deps.Logger.Warn("write job context", "job_id", job.ID, "error", err)
	}
}

// internalMayRead mirrors upstream's authorizeInternal: the executor service
// token reads any job, a runner token only its own job, and every other
// internal token has no access to a job's context.
func internalMayRead(claims *internalauth.Claims, job store.Job) bool {
	switch internalauth.Classify(claims) {
	case internalauth.TypeExecutorService:
		return true
	case internalauth.TypeWorkspaceExecutor:
		return claims.JobID == strconv.FormatInt(job.ID, 10) &&
			strings.EqualFold(claims.OrganizationID, job.OrganizationID) &&
			strings.EqualFold(claims.WorkspaceID, job.WorkspaceID)
	default:
		return false
	}
}

func (h *Handler) writeContextUnavailable(w http.ResponseWriter) {
	const retryAfter = 5
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"structuredOutputStatus": structuredOutputStatus{State: "UNAVAILABLE"},
		"retryAfterSeconds":      retryAfter,
	})
}
