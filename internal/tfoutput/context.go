package tfoutput

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// The executor writes policy evaluations straight to the database instead of
// posting a context document, so GET /context/v1/{jobId} is derived from the
// stored evaluation and the archived plan JSON. The UI reads the same fields
// upstream's context document carries, which is what the approval dialog and
// the run page use to decide whether a run can be approved.

const (
	// planCacheTTL absorbs the run page's five-second poll without re-reading
	// and re-decoding the archived plan JSON every time.
	planCacheTTL     = 30 * time.Second
	maxPlanJSONSize  = 64 << 20
	maxStateJSONSize = 100 << 20
	// applyStepNumber is the executor's step number for the apply step, whose
	// state archive carries the run's outputs.
	applyStepNumber int32 = 200
	// planStepNumber is the executor's step number for the plan step, whose
	// archived JSON seeds the apply view.
	planStepNumber int32 = 100
	// maxApplyLogSize bounds the console text read to derive apply statuses.
	maxApplyLogSize = 10 << 20
)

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

type noChangePlan struct {
	PlanStepID string `json:"planStepId"`
}

// terraformOutput is one entry of terraformOutputs, matching upstream's
// TerraformOutputsService. A sensitive output carries a null value.
type terraformOutput struct {
	Name      string `json:"name"`
	Type      any    `json:"type"`
	Sensitive bool   `json:"sensitive"`
	Value     any    `json:"value"`
}

type jobContextResponse struct {
	PolicyEvaluation       *policyEvaluationContext     `json:"policyEvaluation,omitempty"`
	StructuredOutputStatus *structuredOutputStatus      `json:"structuredOutputStatus,omitempty"`
	PlanStructuredOutput   map[string][]planChange      `json:"planStructuredOutput,omitempty"`
	ApplyStructuredOutput  map[string][]applyChange     `json:"applyStructuredOutput,omitempty"`
	JobDiagnostics         map[string][]diagnostic      `json:"jobDiagnostics,omitempty"`
	TerrakubeUI            map[string]string            `json:"terrakubeUI,omitempty"`
	NoChangePlan           *noChangePlan                `json:"noChangePlan,omitempty"`
	TerraformOutputs       map[string][]terraformOutput `json:"terraformOutputs,omitempty"`
}

type cachedPlan struct {
	changes     []planChange
	diagnostics []diagnostic
	expires     time.Time
}

type cachedOutputs struct {
	outputs []terraformOutput
	expires time.Time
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
	r.Get("/{jobID}/stream", h.streamContext)
	r.Post("/{jobID}", h.saveContext)
	r.Post("/{jobID}/patch", h.patchContext)
	return r
}

// jobForRead loads the job and enforces the same access rules as the log
// endpoints, answering the failure itself.
func (h *Handler) jobForRead(w http.ResponseWriter, r *http.Request) (store.Job, bool) {
	jobID, err := strconv.ParseInt(chi.URLParam(r, "jobID"), 10, 64)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return store.Job{}, false
	}
	job, err := h.deps.Store.GetJob(r.Context(), jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return store.Job{}, false
	}
	if err != nil {
		h.deps.Logger.Error("load job for context", "job_id", jobID, "error", err)
		h.writeContextUnavailable(w)
		return store.Job{}, false
	}
	if claims, ok := internalauth.ClaimsFromContext(r.Context()); ok {
		if !internalMayRead(claims, job) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return store.Job{}, false
		}
	} else if identity, ok := internalauth.IdentityFromContext(r.Context()); ok {
		allowed, err := h.userMayRead(r.Context(), identity, job)
		if err != nil {
			h.deps.Logger.Error("resolve context access", "job_id", job.ID, "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return store.Job{}, false
		}
		if !allowed {
			http.Error(w, "forbidden", http.StatusForbidden)
			return store.Job{}, false
		}
	}
	return job, true
}

func (h *Handler) getContext(w http.ResponseWriter, r *http.Request) {
	job, ok := h.jobForRead(w, r)
	if !ok {
		return
	}

	// An upstream executor publishes the whole document; when one is stored it
	// is the authority and is returned sanitized. This executor writes none, so
	// the derived document below serves its runs.
	if stored, exists, err := h.storedContext(r.Context(), job.ID); err == nil && exists {
		if sanitized, err := sanitizeContextDocument(stored); err == nil {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(sanitized)
			return
		} else {
			h.deps.Logger.Warn("sanitize stored context", "job_id", job.ID, "error", err)
		}
	} else if err != nil {
		h.deps.Logger.Warn("read stored context", "job_id", job.ID, "error", err)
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
	}

	steps, err := h.deps.Store.ListStepsByJob(r.Context(), job.ID)
	if err != nil {
		h.deps.Logger.Error("list steps for context", "job_id", job.ID, "error", err)
		h.writeContextUnavailable(w)
		return
	}
	var structuredPlan []planChange
	for _, step := range steps {
		changes, diagnostics, ok := h.planChanges(r.Context(), job, step)
		if !ok {
			continue
		}
		if response.PlanStructuredOutput == nil {
			response.PlanStructuredOutput = make(map[string][]planChange)
			response.JobDiagnostics = make(map[string][]diagnostic)
			response.TerrakubeUI = make(map[string]string)
		}
		response.PlanStructuredOutput[step.ID] = changes
		response.JobDiagnostics[step.ID] = diagnostics
		response.TerrakubeUI[step.ID] = structuredPlanMarker
		if step.StepNumber == planStepNumber && structuredPlan == nil {
			structuredPlan = changes
		}
		if len(changes) == 0 && response.NoChangePlan == nil {
			response.NoChangePlan = &noChangePlan{PlanStepID: step.ID}
		}
	}

	// The apply view is only derived once the step is terminal, so a running
	// apply keeps showing its log instead of a page of pending rows.
	if structuredPlan != nil {
		for _, step := range steps {
			if step.StepNumber != applyStepNumber || !isTerminal(step.Status) {
				continue
			}
			response.ApplyStructuredOutput = map[string][]applyChange{
				step.ID: applyChangesFromLog(structuredPlan, h.stepLog(r.Context(), job, step), applyStepStatus(step)),
			}
			break
		}
	}

	for _, step := range steps {
		if step.StepNumber != applyStepNumber {
			continue
		}
		outputs, ok := h.terraformOutputs(r.Context(), job)
		if ok {
			if response.TerraformOutputs == nil {
				response.TerraformOutputs = make(map[string][]terraformOutput)
			}
			response.TerraformOutputs[step.ID] = outputs
		}
		break
	}

	if response.PlanStructuredOutput != nil || response.ApplyStructuredOutput != nil || response.TerraformOutputs != nil || response.PolicyEvaluation != nil {
		response.StructuredOutputStatus = &structuredOutputStatus{State: "PERSISTED"}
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

// planChanges derives one step's structured plan from the JSON the executor
// archived next to the saved plan. A missing object means the step is not a
// plan (or predates the archive), so it is skipped rather than treated as an
// empty plan.
func (h *Handler) planChanges(ctx context.Context, job store.Job, step store.Step) ([]planChange, []diagnostic, bool) {
	key := strconv.FormatInt(job.ID, 10) + "/" + step.ID
	if cached, ok := h.plans.Load(key); ok {
		entry := cached.(cachedPlan)
		if time.Now().Before(entry.expires) {
			return entry.changes, entry.diagnostics, true
		}
		h.plans.Delete(key)
	}
	if h.deps.Storage == nil {
		return nil, nil, false
	}

	objectKey := h.deps.Layout.PlanJSON(job.OrganizationID, job.WorkspaceID, strconv.FormatInt(job.ID, 10), step.ID)
	reader, err := h.deps.Storage.Get(ctx, objectKey)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil, false
	}
	if err != nil {
		h.deps.Logger.Warn("read archived plan JSON", "job_id", job.ID, "step_id", step.ID, "error", err)
		return nil, nil, false
	}
	defer reader.Close()

	document, err := io.ReadAll(io.LimitReader(reader, maxPlanJSONSize))
	if err != nil {
		h.deps.Logger.Warn("decode archived plan JSON", "job_id", job.ID, "step_id", step.ID, "error", err)
		return nil, nil, false
	}
	changes, diagnostics, err := buildPlan(document)
	if err != nil {
		h.deps.Logger.Warn("build structured plan", "job_id", job.ID, "step_id", step.ID, "error", err)
		return nil, nil, false
	}
	h.plans.Store(key, cachedPlan{changes: changes, diagnostics: diagnostics, expires: time.Now().Add(planCacheTTL)})
	return changes, diagnostics, true
}

// stepLog returns the step's archived console output, falling back to the
// inline copy on the step row.
func (h *Handler) stepLog(ctx context.Context, job store.Job, step store.Step) string {
	if h.deps.Storage != nil {
		key := h.deps.Layout.Output(job.OrganizationID, job.ID, step.ID)
		if reader, err := h.deps.Storage.Get(ctx, key); err == nil {
			defer reader.Close()
			if document, err := io.ReadAll(io.LimitReader(reader, maxApplyLogSize)); err == nil {
				return string(document)
			}
		}
	}
	if step.Output != nil {
		return *step.Output
	}
	return ""
}

func applyStepStatus(step store.Step) string {
	if step.Status == nil {
		return ""
	}
	return *step.Status
}

type stateOutput struct {
	Value     any  `json:"value"`
	Type      any  `json:"type"`
	Sensitive bool `json:"sensitive"`
}

type stateDocument struct {
	Outputs map[string]stateOutput `json:"outputs"`
}

// terraformOutputs reads the outputs from the state the executor archived for
// the job. A sensitive output keeps its metadata but loses its value, matching
// upstream's TerraformOutputsService.
func (h *Handler) terraformOutputs(ctx context.Context, job store.Job) ([]terraformOutput, bool) {
	key := strconv.FormatInt(job.ID, 10)
	if cached, ok := h.outputs.Load(key); ok {
		entry := cached.(cachedOutputs)
		if time.Now().Before(entry.expires) {
			return entry.outputs, true
		}
		h.outputs.Delete(key)
	}
	if h.deps.Storage == nil {
		return nil, false
	}

	jobReference := strconv.FormatInt(job.ID, 10)
	history, err := h.deps.Store.GetHistoryByJobReference(ctx, store.GetHistoryByJobReferenceParams{
		WorkspaceID:  job.WorkspaceID,
		JobReference: &jobReference,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false
	}
	if err != nil {
		h.deps.Logger.Warn("load state history for context", "job_id", job.ID, "error", err)
		return nil, false
	}

	reader, err := h.deps.Storage.Get(ctx, h.deps.Layout.JSONState(job.OrganizationID, job.WorkspaceID, history.ID))
	if errors.Is(err, storage.ErrNotFound) {
		return nil, false
	}
	if err != nil {
		h.deps.Logger.Warn("read archived state for context", "job_id", job.ID, "error", err)
		return nil, false
	}
	defer reader.Close()

	document, err := io.ReadAll(io.LimitReader(reader, maxStateJSONSize))
	if err != nil {
		h.deps.Logger.Warn("decode archived state for context", "job_id", job.ID, "error", err)
		return nil, false
	}
	var state stateDocument
	if err := json.Unmarshal(document, &state); err != nil {
		h.deps.Logger.Warn("parse archived state for context", "job_id", job.ID, "error", err)
		return nil, false
	}
	if len(state.Outputs) == 0 {
		return nil, false
	}

	names := make([]string, 0, len(state.Outputs))
	for name := range state.Outputs {
		names = append(names, name)
	}
	sort.Strings(names)
	outputs := make([]terraformOutput, 0, len(names))
	for _, name := range names {
		output := state.Outputs[name]
		value := output.Value
		if output.Sensitive {
			value = nil
		}
		outputs = append(outputs, terraformOutput{
			Name:      name,
			Type:      output.Type,
			Sensitive: output.Sensitive,
			Value:     value,
		})
	}
	h.outputs.Store(key, cachedOutputs{outputs: outputs, expires: time.Now().Add(planCacheTTL)})
	return outputs, true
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
