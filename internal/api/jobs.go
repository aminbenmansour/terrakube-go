package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/policy"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// isCancelledStatus reports a terminal cancel, whichever spelling stored it.
func isCancelledStatus(status string) bool {
	switch strings.ToLower(status) {
	case "cancelled", "canceled":
		return true
	}
	return false
}

// jobStatuses are the values upstream's Job.status enum accepts. It is
// case-sensitive: "CANCELLED" is rejected with 400 by a live 2.34.3.
var jobStatuses = map[string]bool{
	"pending": true, "queue": true, "running": true, "waitingApproval": true,
	"completed": true, "failed": true, "cancelled": true, "rejected": true,
	"approved": true, "noChanges": true, "notExecuted": true, "NeverExecuted": true,
}

type jobAttrs struct {
	Status *string `json:"status"`
}

// jobCreateAttrs are the attributes the UI's new-run dialog sends. Upstream
// exposes more on the job, but the scheduler owns them.
type jobCreateAttrs struct {
	CommitID          *string        `json:"commitId"`
	OverrideBranch    *string        `json:"overrideBranch"`
	ReplaceAddrs      []string       `json:"replaceAddrs"`
	TargetAddrs       []string       `json:"targetAddrs"`
	TemplateReference *string        `json:"templateReference"`
	Via               *string        `json:"via"`
	Variables         map[string]any `json:"variables"`
}

var jobAttributes = map[string]bool{
	"variables": true, "encryptedVariables": true, "variableNames": true, "variablesAsArguments": true,
	"comments": true, "status": true, "approvedBy": true, "approvedAt": true, "output": true,
	"commitId": true, "terraformPlan": true, "terraformPlanArtifacts": true,
	"terraformPlanArtifactsChecksum": true, "approvalTeam": true, "overrideSource": true,
	"overrideBranch": true, "templateReference": true, "via": true, "refresh": true,
	"planChanges": true, "refreshOnly": true, "resolvedTerraformVersion": true, "prNumber": true,
	"prCommentError": true, "triggeredByJobId": true, "cascadeDepth": true,
	"dispatchFailureCount": true, "dispatchFirstFailureAt": true, "dispatchLastAttemptAt": true,
	"dispatchNextRetryAt": true, "dispatchLastError": true, "targetAddrs": true,
	"replaceAddrs": true,
	"createdBy":    true, "createdDate": true, "updatedBy": true, "updatedDate": true,
}

var jobCreateOnlyAttributes = map[string]bool{
	"variables": true, "encryptedVariables": true,
	"variableNames": true, "variablesAsArguments": true,
}

// createJob serves the UI's new-run dialog. Upstream creates the job through
// Elide and the scheduler fills in its steps; this API creates the row, seeds
// the template's steps and hands the run to the queue.
func (a *API) createJob(w http.ResponseWriter, r *http.Request) {
	data, err := jsonapi.DecodeRequest(r)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", err.Error())
		return
	}
	if !requireType(w, data, "job") {
		return
	}
	if !requireKnownAttributes(w, data, "job", jobAttributes) {
		return
	}
	workspaceID, present, err := jsonapi.RelationshipID(data, "workspace")
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", err.Error())
		return
	}
	if !present || workspaceID == "" {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", "The run requires a workspace.")
		return
	}
	ws, err := a.deps.Store.GetWorkspace(r.Context(), workspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "Unknown identifier ["+workspaceID+"] for workspace")
			return
		}
		if !a.writeStoreError(w, "get run workspace", err) {
			a.internalError(w, "get run workspace", err)
		}
		return
	}
	if ws.OrganizationID != param(r, "organizationID") {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "The requested resource does not exist.")
		return
	}
	access, err := a.resolveWorkspaceAuthorization(r, ws)
	if err != nil {
		a.internalError(w, "resolve workspace access", err)
		return
	}
	// Creating a job needs plan rights; "manage job" would also match an
	// approve-only grant, which must not queue runs.
	if !access.Owner && !access.Permissions.PlanJob {
		writePermissionDenied(w, http.MethodPost)
		return
	}

	attrs, err := jsonapi.DecodeAttributes[jobCreateAttrs](data)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attributes", err.Error())
		return
	}
	var variablesPayload, variableNames string
	if len(attrs.Variables) > 0 {
		if !access.Owner && !access.Permissions.ManageWorkspace {
			jsonapi.WriteError(w, http.StatusForbidden, "Forbidden",
				"Setting job variables requires permission to manage the workspace")
			return
		}
		variablesPayload, variableNames, err = parseJobVariables(attrs.Variables)
		if err != nil {
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", err.Error())
			return
		}
	}
	if attrs.TemplateReference == nil || strings.TrimSpace(*attrs.TemplateReference) == "" {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Value", "A run requires a template.")
		return
	}
	template, err := a.deps.Store.GetTemplate(r.Context(), *attrs.TemplateReference)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			jsonapi.WriteError(w, http.StatusNotFound, "Not Found",
				"Unknown identifier ["+*attrs.TemplateReference+"] for template")
			return
		}
		if !a.writeStoreError(w, "get run template", err) {
			a.internalError(w, "get run template", err)
		}
		return
	}
	if template.OrganizationID != ws.OrganizationID {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "The requested resource does not exist.")
		return
	}
	tcl := template.Tcl

	// The right to plan is not the right to change infrastructure with nobody
	// in the loop: a destroy without approval needs destroyJob, and on a
	// workspace that asks for approval an apply without one needs approveJob.
	if !access.Owner && jobflow.TemplateDestroys(tcl) == jobflow.DestructionWithoutApproval && !access.Permissions.DestroyJob {
		jsonapi.WriteError(w, http.StatusForbidden, "Forbidden", destroyRefusal(ws))
		return
	}
	if !access.Owner && ws.RequireApproveToApply && jobflow.AppliesWithoutApproval(tcl) && !access.Permissions.ApproveJob {
		jsonapi.WriteError(w, http.StatusForbidden, "Forbidden", applyRefusal(ws))
		return
	}
	if reason := runBranchRefusal(ws, attrs.OverrideBranch, attrs.CommitID, tcl); reason != "" {
		jsonapi.WriteError(w, http.StatusForbidden, "Forbidden", reason)
		return
	}
	if a.deps.Queue == nil {
		jsonapi.WriteError(w, http.StatusServiceUnavailable, "Service Unavailable", "The run queue is not configured.")
		return
	}

	via := "UI"
	if attrs.Via != nil && strings.TrimSpace(*attrs.Via) != "" {
		via = *attrs.Via
	}
	job, err := a.deps.Store.CreateJob(r.Context(), store.CreateJobParams{
		OrganizationID:    ws.OrganizationID,
		WorkspaceID:       ws.ID,
		Status:            "pending",
		Via:               via,
		Refresh:           true,
		PlanChanges:       true,
		CreatedBy:         callerEmail(r),
		Tcl:               tcl,
		TemplateReference: attrs.TemplateReference,
		CommitID:          attrs.CommitID,
		OverrideBranch:    attrs.OverrideBranch,
	})
	if err != nil {
		a.internalError(w, "create job", err)
		return
	}
	if len(attrs.Variables) > 0 {
		updated, err := a.deps.Store.SetJobVariables(r.Context(), store.SetJobVariablesParams{
			ID:                 job.ID,
			EncryptedVariables: &variablesPayload,
			VariableNames:      &variableNames,
		})
		if err != nil {
			_ = a.deps.Store.DeleteJob(r.Context(), job.ID)
			if !a.writeStoreError(w, "store job variables", err) {
				a.internalError(w, "store job variables", err)
			}
			return
		}
		job = updated
	}
	if err := jobflow.CreateSteps(r.Context(), a.deps.Store, job.ID, jobflow.Seed(tcl)); err != nil {
		_ = a.deps.Store.DeleteJob(r.Context(), job.ID)
		a.internalError(w, "create run steps", err)
		return
	}
	if err := a.storeRunAddresses(r.Context(), job.ID, attrs.TargetAddrs, attrs.ReplaceAddrs); err != nil {
		_ = a.deps.Store.DeleteJob(r.Context(), job.ID)
		a.internalError(w, "store run addresses", err)
		return
	}
	_ = a.deps.Store.SetWorkspaceLastJob(r.Context(), store.SetWorkspaceLastJobParams{
		ID:            ws.ID,
		LastJobStatus: "pending",
	})
	if _, err := a.deps.Queue.EnqueueJob(r.Context(), job.ID, ws.AgentID); err != nil {
		_, _ = a.deps.Store.UpdateJobStatus(r.Context(), store.UpdateJobStatusParams{ID: job.ID, Status: "failed"})
		a.internalError(w, "enqueue run", err)
		return
	}
	jsonapi.Write(w, http.StatusCreated, jsonapi.Document{Data: jobResource(job)}, jsonapi.ParseFieldsets(r))
}

func (a *API) listJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := a.deps.Store.ListJobsByOrganization(r.Context(), param(r, "organizationID"))
	if err != nil {
		if !a.writeStoreError(w, "list jobs", err) {
			a.internalError(w, "list jobs", err)
		}
		return
	}

	resources := make([]jsonapi.Resource, 0, len(jobs))
	for _, job := range jobs {
		resources = append(resources, jobResource(job))
	}
	jsonapi.WriteCollection(w, http.StatusOK, resources, len(resources), jsonapi.Page{}, jsonapi.ParseFieldsets(r))
}

func (a *API) getJob(w http.ResponseWriter, r *http.Request) {
	job, ok := a.jobInOrganization(w, r)
	if !ok {
		return
	}

	resource := jobResource(job)
	var included []jsonapi.Resource
	want := parseInclude(r)

	if want["step"] {
		steps, err := a.deps.Store.ListStepsByJob(r.Context(), job.ID)
		if err != nil {
			if !a.writeStoreError(w, "list steps", err) {
				a.internalError(w, "list steps", err)
			}
			return
		}
		ids := make([]string, 0, len(steps))
		for _, step := range steps {
			ids = append(ids, step.ID)
			included = append(included, stepResource(step, job.OrganizationID, a.deps.PublicURL))
		}
		resource.Relationships["step"] = jsonapi.LinkList("step", ids...)
	}

	if want["workspace"] {
		ws, err := a.deps.Store.GetWorkspace(r.Context(), job.WorkspaceID)
		if err != nil {
			if !a.writeStoreError(w, "get workspace", err) {
				a.internalError(w, "get workspace", err)
			}
			return
		}
		included = append(included, workspaceResource(ws))
	}

	jsonapi.Write(w, http.StatusOK, jsonapi.Document{Data: resource, Included: included}, jsonapi.ParseFieldsets(r))
}

// updateJob serves the run page's cancel, approve and reject buttons. Upstream
// answers 204 with no body, so this cannot return the updated resource.
func (a *API) updateJob(w http.ResponseWriter, r *http.Request) {
	job, ok := a.jobInOrganization(w, r)
	if !ok {
		return
	}

	data, err := jsonapi.DecodeRequest(r)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", err.Error())
		return
	}
	if !requireType(w, data, "job") {
		return
	}
	if !requireKnownAttributes(w, data, "job", jobAttributes) {
		return
	}
	// Job variables are create-only: the encrypted map and its metadata cannot
	// be written by a PATCH, as upstream's fields are NONE on update.
	for name := range data.Attributes {
		if jobCreateOnlyAttributes[name] {
			writePermissionDenied(w, r.Method)
			return
		}
	}
	if !jsonapi.HasAttribute(data, "status") {
		// Upstream accepts an empty attributes member as a no-op.
		w.WriteHeader(http.StatusNoContent)
		return
	}

	attrs, err := jsonapi.DecodeAttributes[jobAttrs](data)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Attributes", err.Error())
		return
	}
	if attrs.Status == nil {
		jsonapi.WriteError(w, http.StatusConflict, "Conflict", "This operation conflicts with data that already exists.")
		return
	}
	status := *attrs.Status
	if !jobStatuses[status] {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Value", "Invalid value: "+status)
		return
	}
	// Upstream's status field is approve-only: the plan role cannot move a run,
	// and a cancel is another status update. The route requires the approve
	// right; a designated approval team and the destroy right narrow it further.
	if (status == "approved" || status == "rejected") && !a.mayDecideApproval(r, job, status) {
		writePermissionDenied(w, r.Method)
		return
	}
	// A cancelled job stays cancelled. The executor may have been handed the run
	// just before the cancel and still reports it running and then finished;
	// accepting that would bring the cancelled run back.
	if isCancelledStatus(job.Status) && !isCancelledStatus(status) {
		jsonapi.WriteError(w, http.StatusConflict, "Conflict", "Job "+strconv.FormatInt(job.ID, 10)+
			" is cancelled and cannot be moved to status '"+status+"'.")
		return
	}
	if status == "approved" && job.Status != "waitingApproval" {
		jsonapi.WriteError(w, http.StatusConflict, "Conflict",
			"Job "+strconv.FormatInt(job.ID, 10)+" cannot be approved from status '"+job.Status+"': only a job that is waiting for approval can be approved.")
		return
	}
	if status == "approved" {
		evaluations, err := a.deps.Store.ListPolicyEvaluationsByJob(r.Context(), job.ID)
		if err != nil {
			a.internalError(w, "load policy evaluations", err)
			return
		}
		if reason := policy.BlockingReason(evaluations); reason != "" {
			jsonapi.WriteError(w, http.StatusConflict, "Conflict", reason)
			return
		}
	}

	// An approval records who approved the run, so the executor knows the
	// approval step is done and runs its commands; every other status is the
	// same call the TFE discard action makes, so jobstatus.Wrap publishes the
	// change to the GraphQL subscriptions.
	if status == "approved" {
		if _, err := a.deps.Store.ApproveJob(r.Context(), store.ApproveJobParams{
			ID:         job.ID,
			ApprovedBy: callerEmail(r),
		}); err != nil {
			if !a.writeStoreError(w, "approve job", err) {
				a.internalError(w, "approve job", err)
			}
			return
		}
	} else if _, err := a.deps.Store.UpdateJobStatus(r.Context(), store.UpdateJobStatusParams{ID: job.ID, Status: status}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// A cancel committed between the load above and this update; the
			// conditional update refused to overwrite it.
			jsonapi.WriteError(w, http.StatusConflict, "Conflict", "Job "+strconv.FormatInt(job.ID, 10)+
				" is cancelled and cannot be moved to status '"+status+"'.")
			return
		}
		if !a.writeStoreError(w, "update job status", err) {
			a.internalError(w, "update job status", err)
		}
		return
	}
	if isCancelledStatus(status) {
		if err := a.deps.Store.CancelOpenSteps(r.Context(), job.ID); err != nil {
			a.internalError(w, "cancel open steps", err)
			return
		}
	}
	if jobIsTerminal(status) {
		a.cleanupPlanArtifacts(r.Context(), job)
	}
	_ = a.deps.Store.SetWorkspaceLastJob(r.Context(), store.SetWorkspaceLastJobParams{
		ID:            job.WorkspaceID,
		LastJobStatus: status,
	})
	// A decision wakes the run: an approval runs the step's commands and
	// continues the flow, a rejection runs its onReject scripts. Nothing else
	// would hand the waiting run back to the executor.
	// A failed publish is retried by the wake sweeper, which selects decided
	// runs whose approval step is still pending.
	if (status == "approved" || status == "rejected") && a.deps.Queue != nil {
		// The workspace decides the stream; a failed read only loses the agent
		// binding, and the shared executor still runs the job.
		var agentID *string
		if ws, err := a.deps.Store.GetWorkspace(r.Context(), job.WorkspaceID); err == nil {
			agentID = ws.AgentID
		}
		if _, err := a.deps.Queue.EnqueueJob(r.Context(), job.ID, agentID); err != nil {
			a.deps.Logger.Warn("could not wake the run after an approval decision",
				"job_id", job.ID, "status", status, "error", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// jobIsTerminal reports a status no later update moves a run out of.
func jobIsTerminal(status string) bool {
	switch strings.ToLower(status) {
	case "completed", "failed", "cancelled", "canceled", "rejected", "nochanges", "notexecuted", "neverexecuted":
		return true
	default:
		return false
	}
}

// cleanupPlanArtifacts deletes the bundle a plan step stored for its apply step
// once the run is over, and clears its location. The executor does this after a
// successful apply; this covers a cancelled or rejected run that never gets
// there. Best effort, as upstream's JobArtifactsCleanupHook.
func (a *API) cleanupPlanArtifacts(ctx context.Context, job store.Job) {
	if a.deps.Storage == nil || job.TerraformPlanArtifacts == nil || strings.TrimSpace(*job.TerraformPlanArtifacts) == "" {
		return
	}
	if err := a.deps.Storage.Delete(ctx, *job.TerraformPlanArtifacts); err != nil {
		a.deps.Logger.Warn("could not delete the plan artifacts bundle", "job_id", job.ID, "error", err)
	}
	if err := a.deps.Store.ClearJobPlanArtifacts(ctx, job.ID); err != nil {
		a.deps.Logger.Warn("could not clear the plan artifacts location", "job_id", job.ID, "error", err)
	}
}

// mayDecideApproval applies upstream's approval checks: the run's approval team
// must name one of the caller's groups, and approving a flow that destroys
// needs the destroy right. The route already required the approve right.
func (a *API) mayDecideApproval(r *http.Request, job store.Job, status string) bool {
	if a.callerIsOwner(r) {
		return true
	}
	if status == "approved" && jobDestroys(job) {
		access, _ := authorizationFrom(r.Context())
		if !access.Permissions.DestroyJob {
			return false
		}
	}
	if job.ApprovalTeam == nil || *job.ApprovalTeam == "" {
		return true
	}
	identity, ok := auth.IdentityFromContext(r.Context())
	return ok && slices.Contains(identity.Groups, *job.ApprovalTeam)
}

// jobDestroys reports whether the run's flow destroys. A Terraform CLI run has
// no flow of its own and carries the destroy command instead.
func jobDestroys(job store.Job) bool {
	if job.Tcl != nil && strings.TrimSpace(*job.Tcl) != "" {
		return jobflow.TemplateDestroys(job.Tcl) != jobflow.DestructionNo
	}
	return job.Command != nil && strings.EqualFold(*job.Command, "destroy")
}

// storeRunAddresses records the resources a run targets or replaces, as the
// executor's -target/-replace flags and the run details read them.
func (a *API) storeRunAddresses(ctx context.Context, jobID int64, targets, replaces []string) error {
	if len(targets) == 0 && len(replaces) == 0 {
		return nil
	}
	for kind, addresses := range map[string][]string{"TARGET": targets, "REPLACE": replaces} {
		for _, name := range addresses {
			if _, err := a.deps.Store.CreateAddress(ctx, store.CreateAddressParams{
				ID: uuid.NewString(), Name: name, Type: kind, JobID: jobID,
			}); err != nil {
				return err
			}
		}
	}
	_, err := a.deps.Store.SetJobAddresses(ctx, store.SetJobAddressesParams{
		ID:           jobID,
		TargetAddrs:  jsonList(targets),
		ReplaceAddrs: jsonList(replaces),
	})
	return err
}

// jsonList stores a list as JSON, or NULL when the run named none, as
// upstream's string list converter does.
func jsonList(values []string) *string {
	if len(values) == 0 {
		return nil
	}
	encoded, _ := json.Marshal(values)
	value := string(encoded)
	return &value
}

// runBranchRefusal mirrors upstream's WorkspaceBranchPolicy.violation for a run
// a user starts: a plan-only template may run anywhere; a template that can
// change infrastructure has to use the configured branch and its tip.
func runBranchRefusal(ws store.Workspace, overrideBranch, commitID *string, tcl *string) string {
	if !ws.RestrictApplyToConfiguredBranch || jobflow.IsPlanOnly(tcl) {
		return ""
	}
	configured := configuredBranch(ws.Branch)
	branch := configured
	if overrideBranch != nil && strings.TrimSpace(*overrideBranch) != "" {
		branch = shortRef(*overrideBranch)
	}
	if branch != configured {
		return "Workspace " + ws.Name + " only allows plan runs on branches other than " + configured +
			". Use a plan-only template for branch " + branch + ", or run this template on " + configured + "."
	}
	if commitID != nil && strings.TrimSpace(*commitID) != "" {
		return "Workspace " + ws.Name + " only allows a run that can change infrastructure to use the tip of branch " +
			configured + ". Remove the commit id or use a plan-only template."
	}
	return ""
}

// configuredBranch is the first branch a workspace names, without a refs/ prefix.
func configuredBranch(value *string) string {
	if value == nil {
		return ""
	}
	return shortRef(strings.Split(*value, ",")[0])
}

func shortRef(ref string) string {
	ref = strings.TrimSpace(ref)
	ref = strings.TrimPrefix(ref, "refs/heads/")
	return strings.TrimPrefix(ref, "refs/tags/")
}

// The run-right refusals match upstream's JobRunRights messages.
func destroyRefusal(ws store.Workspace) string {
	return "Your teams can plan in workspace " + ws.Name + " but cannot start a run that destroys without an " +
		"approval step. Use a template that asks for an approval first, or ask an administrator of the workspace " +
		"for the destroy permission."
}

func applyRefusal(ws store.Workspace) string {
	return "Workspace " + ws.Name + " requires the permission to approve runs to start an apply that has no " +
		"approval step. Use a template that asks for an approval first, or ask an administrator of the workspace " +
		"for the approve permission."
}

// jobInOrganization loads the job and proves it belongs to the organization in
// the path, the same way the nested workspace routes do.
func (a *API) jobInOrganization(w http.ResponseWriter, r *http.Request) (store.Job, bool) {
	id, err := strconv.ParseInt(param(r, "jobID"), 10, 64)
	if err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Value", "Invalid value: "+param(r, "jobID"))
		return store.Job{}, false
	}
	job, err := a.deps.Store.GetJob(r.Context(), id)
	if err != nil {
		if !a.writeStoreError(w, "get job", err) {
			a.internalError(w, "get job", err)
		}
		return store.Job{}, false
	}
	if job.OrganizationID != param(r, "organizationID") {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "The requested resource does not exist.")
		return store.Job{}, false
	}
	return job, true
}

// jobResource carries every attribute upstream exposes, including the ones whose
// columns we do not have yet: they are null (or the column default) rather than
// missing, so a client that reads them sees null instead of undefined.
func jobResource(job store.Job) jsonapi.Resource {
	return jsonapi.Resource{
		Type: "job",
		ID:   strconv.FormatInt(job.ID, 10),
		Attributes: map[string]any{
			"approvalTeam":                   job.ApprovalTeam,
			"approvedAt":                     timestamp(job.ApprovedAt),
			"approvedBy":                     job.ApprovedBy,
			"cascadeDepth":                   0,
			"comments":                       job.Comments,
			"commitId":                       job.CommitID,
			"createdBy":                      job.CreatedBy,
			"createdDate":                    timestamp(job.CreatedDate),
			"dispatchFailureCount":           0,
			"dispatchFirstFailureAt":         nil,
			"dispatchLastAttemptAt":          nil,
			"dispatchLastError":              nil,
			"dispatchNextRetryAt":            nil,
			"output":                         job.Output,
			"overrideBranch":                 job.OverrideBranch,
			"overrideSource":                 job.OverrideSource,
			"planChanges":                    job.PlanChanges,
			"prCommentError":                 job.PrCommentError,
			"prNumber":                       job.PrNumber,
			"refresh":                        job.Refresh,
			"refreshOnly":                    false,
			"replaceAddrs":                   jsonStringList(job.ReplaceAddrs),
			"resolvedTerraformVersion":       job.ResolvedTerraformVersion,
			"status":                         job.Status,
			"targetAddrs":                    jsonStringList(job.TargetAddrs),
			"templateReference":              job.TemplateReference,
			"terraformPlan":                  nil,
			"terraformPlanArtifacts":         job.TerraformPlanArtifacts,
			"terraformPlanArtifactsChecksum": job.TerraformPlanArtifactsChecksum,
			"triggeredByJobId":               nil,
			"updatedBy":                      job.UpdatedBy,
			"updatedDate":                    timestamp(job.UpdatedDate),
			"variableNames":                  jsonStringList(job.VariableNames),
			"variablesAsArguments":           job.VariablesAsArguments,
			"via":                            job.Via,
		},
		Relationships: map[string]jsonapi.Relationship{
			"organization": jsonapi.Link("organization", job.OrganizationID),
			"workspace":    jsonapi.Link("workspace", job.WorkspaceID),
		},
	}
}

// jsonStringList renders one of the JSON lists stored on the job; a run
// without one, or a row written before the column existed, lists none.
func jsonStringList(stored *string) []string {
	if stored == nil || *stored == "" {
		return nil
	}
	var names []string
	if err := json.Unmarshal([]byte(*stored), &names); err != nil {
		return nil
	}
	return names
}

// stepResource is the shape upstream returns inside include=step. Our step rows
// carry a single log status rather than the delivery bookkeeping, so the
// delivery fields are the durable default upstream uses.
// stepResource serializes a step. Upstream keeps a /tfoutput/v1 URL in
// output, not the log text, and the UI fetches whatever it finds there; a
// relative URL is resolved against the API origin when PublicURL is unset.
func stepResource(step store.Step, organizationID, publicURL string) jsonapi.Resource {
	var output any
	if step.Output != nil && *step.Output != "" {
		output = fmt.Sprintf("%s/tfoutput/v1/organization/%s/job/%d/step/%s",
			strings.TrimRight(publicURL, "/"), organizationID, step.JobID, step.ID)
	}
	return jsonapi.Resource{
		Type: "step",
		ID:   step.ID,
		Attributes: map[string]any{
			"deliveryRevision":  nil,
			"deliveryState":     "NOT_DURABLE",
			"deliveryTimestamp": nil,
			"name":              step.Name,
			"output":            output,
			"status":            step.Status,
			"stepNumber":        step.StepNumber,
		},
		Relationships: map[string]jsonapi.Relationship{
			"job": jsonapi.Link("job", strconv.FormatInt(step.JobID, 10)),
		},
	}
}

func timestamp(t pgtype.Timestamptz) any {
	if !t.Valid {
		return nil
	}
	return t.Time.UTC().Format(time.RFC3339)
}
