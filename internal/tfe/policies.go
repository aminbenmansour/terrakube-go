package tfe

import (
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/rbac"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// evaluationFailed is the status the executor stores when the policy engine
// ran and reported violations, or could not run at all.
const evaluationFailed = "FAILED"

// policyCheckResource mirrors upstream buildPolicyCheckModel. The status
// collapses the stored evaluation into what the Terraform CLI and the UI read;
// "overridden" only appears once a soft violation has an override row.
func policyCheckResource(row store.ListPolicyEvaluationsByJobRow) jsonapi.Resource {
	status := "passed"
	switch {
	case row.HardMandatoryViolations > 0:
		status = "hard_failed"
	case row.SoftMandatoryViolations > 0 && row.OverrideID != nil:
		status = "overridden"
	case row.SoftMandatoryViolations > 0:
		status = "soft_failed"
	case row.Status == evaluationFailed:
		status = "errored"
	}

	created := time.Now().UTC()
	if row.CreatedDate.Valid {
		created = row.CreatedDate.Time.UTC()
	}
	timestamps := map[string]any{}
	switch status {
	case "passed":
		timestamps["passed-at"] = created
	case "hard_failed":
		timestamps["hard-failed-at"] = created
	case "soft_failed":
		timestamps["soft-failed-at"] = created
	case "overridden":
		timestamps["soft-failed-at"] = created
	}

	return jsonapi.Resource{
		Type: "policy-checks",
		ID:   row.ID,
		Attributes: map[string]any{
			"scope":  "workspace",
			"status": status,
			"actions": map[string]any{
				"is-overridable": row.HardMandatoryViolations == 0 && row.SoftMandatoryViolations > 0,
			},
			// Override is team-gated upstream; until the override endpoint
			// lands nobody is offered the action here.
			"permissions": map[string]any{"can-override": false},
			"result": map[string]any{
				"passed":          row.PassedRules,
				"hard-failed":     row.HardMandatoryViolations,
				"soft-failed":     row.SoftMandatoryViolations,
				"advisory-failed": row.WarningRules,
				"total-failed":    row.HardMandatoryViolations + row.SoftMandatoryViolations,
				"duration":        100,
				"result": row.HardMandatoryViolations == 0 &&
					(row.SoftMandatoryViolations == 0 || row.OverrideID != nil),
			},
			"status-timestamps": timestamps,
		},
		Relationships: map[string]jsonapi.Relationship{
			"run": jsonapi.Link("runs", "run-"+strconv.FormatInt(row.JobID, 10)),
		},
	}
}

func (a *API) getRunPolicyChecks(w http.ResponseWriter, r *http.Request) {
	job, ws, ok := a.jobAndWorkspace(w, r, "runID")
	if !ok {
		return
	}
	if !a.authorizePolicyRead(w, r, job, ws) {
		return
	}
	rows, err := a.deps.Store.ListPolicyEvaluationsByJob(r.Context(), job.ID)
	if err != nil {
		a.internalError(w, "list policy evaluations", err)
		return
	}
	resources := make([]jsonapi.Resource, 0, len(rows))
	for _, row := range rows {
		resources = append(resources, policyCheckResource(row))
	}
	jsonapi.WriteCollection(w, http.StatusOK, resources, len(resources), jsonapi.Page{})
}

func (a *API) getPolicyCheck(w http.ResponseWriter, r *http.Request) {
	row, err := a.deps.Store.GetPolicyEvaluation(r.Context(), chi.URLParam(r, "checkID"))
	if err != nil {
		if !a.writeStoreError(w, "get policy evaluation", err) {
			a.internalError(w, "get policy evaluation", err)
		}
		return
	}
	job, err := a.deps.Store.GetJob(r.Context(), row.JobID)
	if err != nil {
		if !a.writeStoreError(w, "get policy evaluation run", err) {
			a.internalError(w, "get policy evaluation run", err)
		}
		return
	}
	ws, err := a.deps.Store.GetWorkspace(r.Context(), job.WorkspaceID)
	if err != nil {
		if !a.writeStoreError(w, "get policy evaluation workspace", err) {
			a.internalError(w, "get policy evaluation workspace", err)
		}
		return
	}
	if !a.authorizePolicyRead(w, r, job, ws) {
		return
	}
	jsonapi.WriteResource(w, http.StatusOK, policyCheckResource(store.ListPolicyEvaluationsByJobRow(row)))
}

// authorizePolicyRead requires an organization member, a workspace grant or a
// project grant for a user token, as upstream's validateUserViewWorkspace does.
// Internal and development tokens are trusted the way the rest of the TFE API
// treats them.
func (a *API) authorizePolicyRead(w http.ResponseWriter, r *http.Request, job store.Job, ws store.Workspace) bool {
	identity, ok := internalauth.IdentityFromContext(r.Context())
	if !ok || a.isInstanceOwner(identity) {
		return true
	}
	access, err := rbac.ResolveWorkspace(r.Context(), a.deps.Store, job.OrganizationID, ws.ID, identity.Groups)
	if err != nil {
		a.internalError(w, "resolve policy check access", err)
		return false
	}
	if !access.Member {
		jsonapi.WriteError(w, http.StatusForbidden, "Forbidden", "User does not have permission to view policy checks for this run.")
		return false
	}
	return true
}

func (a *API) isInstanceOwner(identity *internalauth.Identity) bool {
	if identity == nil || identity.Issuer == internalauth.DevIssuer {
		return true
	}
	group := a.deps.AdminGroup
	if group == "" {
		group = "TERRAKUBE_ADMIN"
	}
	return slices.Contains(identity.Groups, group)
}
