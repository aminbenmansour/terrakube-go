package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/drift"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// NewPolicyEvaluation serves upstream's origin-mounted policy evaluation
// endpoint. It queues a policyEvaluation-only run against the last completed
// run's archived plan and answers with the job the console navigates to.
func NewPolicyEvaluation(deps Deps) http.Handler {
	a := &API{deps: deps}
	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.Use(a.authenticate)
	r.Post("/organization/{organizationID}/workspace/{workspaceID}/evaluation", a.triggerPolicyEvaluation)
	return r
}

func writePolicyEvaluationJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writePolicyEvaluationError(w http.ResponseWriter, status int, message string) {
	writePolicyEvaluationJSON(w, status, map[string]string{"message": message})
}

func (a *API) triggerPolicyEvaluation(w http.ResponseWriter, r *http.Request) {
	orgID, orgErr := uuid.Parse(chi.URLParam(r, "organizationID"))
	wsID, wsErr := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if orgErr != nil || wsErr != nil {
		writePolicyEvaluationError(w, http.StatusBadRequest, "Invalid organizationId or workspaceId UUID format")
		return
	}

	ws, err := a.deps.Store.GetWorkspace(r.Context(), wsID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writePolicyEvaluationError(w, http.StatusNotFound, "Workspace not found")
			return
		}
		a.internalError(w, "get policy evaluation workspace", err)
		return
	}
	if ws.OrganizationID != orgID.String() {
		writePolicyEvaluationError(w, http.StatusNotFound, "Workspace does not belong to specified organization")
		return
	}
	if ws.Deleted {
		writePolicyEvaluationError(w, http.StatusBadRequest, "Workspace is deleted")
		return
	}
	if ws.Locked {
		writePolicyEvaluationError(w, http.StatusConflict, "Workspace is currently locked")
		return
	}

	access, err := a.resolveWorkspaceAuthorization(r, ws)
	if err != nil {
		a.internalError(w, "resolve policy evaluation access", err)
		return
	}
	if !access.Owner && (!access.Member || !(access.Permissions.ManageWorkspace || access.Permissions.PlanJob)) {
		writePolicyEvaluationError(w, http.StatusForbidden, "Forbidden")
		return
	}

	sourceJob, err := a.lastCompletedPlan(r, ws)
	if err != nil {
		a.internalError(w, "find policy evaluation plan", err)
		return
	}
	if sourceJob == nil {
		writePolicyEvaluationError(w, http.StatusBadRequest,
			"Workspace has no completed runs with a valid Terraform plan to evaluate")
		return
	}
	if a.deps.Queue == nil {
		writePolicyEvaluationError(w, http.StatusServiceUnavailable, "The run queue is not configured.")
		return
	}

	createdBy := "UI"
	if email := callerEmail(r); email != nil && *email != "" {
		createdBy = *email
	}
	job, err := drift.DispatchEvaluation(r.Context(), a.deps.Store, a.deps.Queue, a.deps.Logger, drift.EvaluationRequest{
		OrganizationID: ws.OrganizationID,
		WorkspaceID:    ws.ID,
		AgentID:        ws.AgentID,
		SourceJobID:    sourceJob.ID,
		Via:            "UI",
		CreatedBy:      createdBy,
	})
	if err != nil {
		a.internalError(w, "queue policy evaluation", err)
		return
	}

	writePolicyEvaluationJSON(w, http.StatusAccepted, map[string]string{
		"jobId":  strconv.FormatInt(job.ID, 10),
		"status": job.Status,
	})
}

// lastCompletedPlan returns the newest completed run (other than a drift
// evaluation) whose plan JSON is archived in object storage.
func (a *API) lastCompletedPlan(r *http.Request, ws store.Workspace) (*store.Job, error) {
	jobs, err := a.deps.Store.ListJobsByWorkspace(r.Context(), ws.ID)
	if err != nil {
		return nil, err
	}
	for i := range jobs {
		job := jobs[i]
		if job.Status != "completed" || job.Deleted || job.Via == "DRIFT" {
			continue
		}
		step, err := a.deps.Store.GetStepByJobAndNumber(r.Context(), store.GetStepByJobAndNumberParams{
			JobID:      job.ID,
			StepNumber: drift.PlanStepNumber,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return nil, err
		}
		if a.deps.Storage == nil {
			return nil, fmt.Errorf("policy evaluation needs object storage")
		}
		key := a.deps.Layout.PlanJSON(ws.OrganizationID, ws.ID, strconv.FormatInt(job.ID, 10), step.ID)
		if _, err := a.deps.Storage.Stat(r.Context(), key); err != nil {
			continue
		}
		return &job, nil
	}
	return nil, nil
}
