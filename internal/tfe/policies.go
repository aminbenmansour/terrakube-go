package tfe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/policy"
	"github.com/aminbenmansour/terrakube-go/internal/rbac"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// evaluationFailed is the status the executor stores when the policy engine
// ran and reported violations, or could not run at all.
const evaluationFailed = "FAILED"

// policyCheckResource mirrors upstream buildPolicyCheckModel. The status
// collapses the stored evaluation into what the Terraform CLI and the UI read;
// "overridden" only appears once a soft violation has an override row.
func policyCheckResource(row store.ListPolicyEvaluationsByJobRow, canOverride bool) jsonapi.Resource {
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

	resource := jsonapi.Resource{
		Type: "policy-checks",
		ID:   row.ID,
		Attributes: map[string]any{
			"scope":  "workspace",
			"status": status,
			"actions": map[string]any{
				"is-overridable": row.HardMandatoryViolations == 0 && row.SoftMandatoryViolations > 0,
			},
			"permissions": map[string]any{
				"can-override": canOverride && row.HardMandatoryViolations == 0 && row.SoftMandatoryViolations > 0,
			},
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
	if row.OverrideID != nil {
		resource.Relationships["override"] = jsonapi.Link("policy-overrides", *row.OverrideID)
	}
	return resource
}

// policyOverrideResource mirrors the Elide `policy_override` resource that
// upstream exposes through the evaluation's relationship.
func policyOverrideResource(row store.PolicyOverride) jsonapi.Resource {
	attributes := map[string]any{
		"overriddenBy":  row.OverriddenBy,
		"justification": row.Justification,
		"createdBy":     derefString(row.CreatedBy),
	}
	if row.OverriddenAt.Valid {
		attributes["overriddenAt"] = row.OverriddenAt.Time.UTC()
	}
	return jsonapi.Resource{
		Type:       "policy-overrides",
		ID:         row.ID,
		Attributes: attributes,
		Relationships: map[string]jsonapi.Relationship{
			"evaluation": jsonapi.Link("policy-checks", row.EvaluationID),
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
	canOverride := a.policyCanOverride(r.Context(), job, ws)
	resources := make([]jsonapi.Resource, 0, len(rows))
	for _, row := range rows {
		resources = append(resources, policyCheckResource(row, canOverride))
	}
	jsonapi.WriteCollection(w, http.StatusOK, resources, len(resources), jsonapi.Page{})
}

func (a *API) getPolicyCheck(w http.ResponseWriter, r *http.Request) {
	row, job, ws, ok := a.policyCheckAndJob(w, r)
	if !ok {
		return
	}
	if !a.authorizePolicyRead(w, r, job, ws) {
		return
	}
	a.writePolicyCheck(r.Context(), w, http.StatusOK, row, r.URL.Query().Get("include"), a.policyCanOverride(r.Context(), job, ws))
}

// getPolicyCheckOutput renders the human-readable summary the CLI and the UI
// show for one check, in upstream's text/plain format. Upstream answers a
// missing evaluation with a 200 and a message rather than a 404.
func (a *API) getPolicyCheckOutput(w http.ResponseWriter, r *http.Request) {
	row, err := a.deps.Store.GetPolicyEvaluation(r.Context(), strings.TrimPrefix(chi.URLParam(r, "checkID"), "polchk-"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "Policy evaluation not found.\n")
			return
		}
		a.internalError(w, "get policy evaluation", err)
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

	var override *store.PolicyOverride
	if row.OverrideID != nil {
		recorded, err := a.deps.Store.GetPolicyOverrideByEvaluation(r.Context(), row.ID)
		if err == nil {
			override = &recorded
		}
	}

	w.Header().Set("Content-Type", "text/plain")
	_, _ = io.WriteString(w, policyCheckOutput(row, override))
}

// policyCheckOutput is upstream's getPolicyCheckOutput text, line for line.
func policyCheckOutput(row store.GetPolicyEvaluationRow, override *store.PolicyOverride) string {
	var b strings.Builder
	b.WriteString("\n------------------------------------------------------------------------\n")
	b.WriteString("\U0001F6E1\uFE0F  TERRAKUBE POLICY GUARDRAILS (OPA)\n")
	b.WriteString("------------------------------------------------------------------------\n")
	if row.PassedRules > 0 {
		fmt.Fprintf(&b, "[PASSED]   %d policy rule(s) passed\n", row.PassedRules)
	}
	if row.WarningRules > 0 {
		fmt.Fprintf(&b, "[ADVISORY] %d advisory warning(s) detected\n", row.WarningRules)
	}
	if row.SoftMandatoryViolations > 0 {
		if override != nil {
			fmt.Fprintf(&b, "[OVERRIDDEN] %d soft mandatory violation(s) overridden by %s\n",
				row.SoftMandatoryViolations, override.OverriddenBy)
			fmt.Fprintf(&b, "             Justification: %s\n", override.Justification)
		} else {
			fmt.Fprintf(&b, "[WARNING]  %d soft mandatory violation(s) requiring override approval\n",
				row.SoftMandatoryViolations)
		}
	}
	if row.HardMandatoryViolations > 0 {
		fmt.Fprintf(&b, "[FAILED]   %d hard mandatory violation(s) blocking execution\n", row.HardMandatoryViolations)
	}
	b.WriteString("------------------------------------------------------------------------\n")
	fmt.Fprintf(&b, "Policy Check Summary: %d Passed, %d Advisory, %d Soft-Mandatory, %d Hard-Mandatory\n",
		row.PassedRules, row.WarningRules, row.SoftMandatoryViolations, row.HardMandatoryViolations)
	switch {
	case row.HardMandatoryViolations > 0:
		b.WriteString("Overall Status: FAILED (Execution Halted)\n")
	case row.SoftMandatoryViolations > 0 && override == nil:
		b.WriteString("Overall Status: REQUIRES OVERRIDE APPROVAL\n")
	case override != nil:
		b.WriteString("Overall Status: OVERRIDDEN (Approved)\n")
	default:
		b.WriteString("Overall Status: PASSED\n")
	}
	b.WriteString("------------------------------------------------------------------------\n\n")
	return b.String()
}

// policyCheckAndJob loads the evaluation named in the path plus its run and
// workspace.
func (a *API) policyCheckAndJob(w http.ResponseWriter, r *http.Request) (store.GetPolicyEvaluationRow, store.Job, store.Workspace, bool) {
	id := strings.TrimPrefix(chi.URLParam(r, "checkID"), "polchk-")
	row, err := a.deps.Store.GetPolicyEvaluation(r.Context(), id)
	if err != nil {
		if !a.writeStoreError(w, "get policy evaluation", err) {
			a.internalError(w, "get policy evaluation", err)
		}
		return store.GetPolicyEvaluationRow{}, store.Job{}, store.Workspace{}, false
	}
	job, err := a.deps.Store.GetJob(r.Context(), row.JobID)
	if err != nil {
		if !a.writeStoreError(w, "get policy evaluation run", err) {
			a.internalError(w, "get policy evaluation run", err)
		}
		return store.GetPolicyEvaluationRow{}, store.Job{}, store.Workspace{}, false
	}
	ws, err := a.deps.Store.GetWorkspace(r.Context(), job.WorkspaceID)
	if err != nil {
		if !a.writeStoreError(w, "get policy evaluation workspace", err) {
			a.internalError(w, "get policy evaluation workspace", err)
		}
		return store.GetPolicyEvaluationRow{}, store.Job{}, store.Workspace{}, false
	}
	return row, job, ws, true
}

func (a *API) writePolicyCheck(ctx context.Context, w http.ResponseWriter, status int, row store.GetPolicyEvaluationRow, include string, canOverride bool) {
	resource := policyCheckResource(store.ListPolicyEvaluationsByJobRow(row), canOverride)
	if !strings.Contains(include, "override") || row.OverrideID == nil {
		jsonapi.WriteResource(w, status, resource)
		return
	}
	override, err := a.deps.Store.GetPolicyOverrideByEvaluation(ctx, row.ID)
	if err != nil {
		if !a.writeStoreError(w, "get policy override", err) {
			a.internalError(w, "get policy override", err)
		}
		return
	}
	jsonapi.Write(w, status, jsonapi.Document{Data: resource, Included: []jsonapi.Resource{policyOverrideResource(override)}})
}

// overridePolicyCheck records an override for a soft-mandatory violation and
// marks the evaluation passed, as upstream's RemoteTfeService does. The run
// can then be approved through the usual action.
func (a *API) overridePolicyCheck(w http.ResponseWriter, r *http.Request) {
	identity, ok := internalauth.IdentityFromContext(r.Context())
	if !ok {
		jsonapi.WriteError(w, http.StatusUnauthorized, "Unauthorized", "A user token is required to override a policy check.")
		return
	}

	row, job, ws, ok := a.policyCheckAndJob(w, r)
	if !ok {
		return
	}
	if row.HardMandatoryViolations > 0 {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", "Cannot override policy check with hard-mandatory violations.")
		return
	}
	if row.SoftMandatoryViolations == 0 {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", "Policy check has no soft-mandatory violations to override.")
		return
	}
	allowed, err := a.canOverridePolicy(r.Context(), job, ws, identity)
	if err != nil {
		a.internalError(w, "resolve policy override permission", err)
		return
	}
	if !allowed {
		jsonapi.WriteError(w, http.StatusForbidden, "Forbidden", "User is not authorized to override this policy check.")
		return
	}

	justification := "Overridden via CLI"
	var body struct {
		Justification string `json:"justification"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err == nil && strings.TrimSpace(body.Justification) != "" {
		justification = strings.TrimSpace(body.Justification)
	}

	// An evaluation has at most one override; repeating the call returns the
	// recorded one instead of failing on the unique evaluation_id.
	if row.OverrideID == nil {
		if _, err := a.deps.Store.CreatePolicyOverride(r.Context(), store.CreatePolicyOverrideParams{
			ID:            uuid.NewString(),
			EvaluationID:  row.ID,
			OverriddenBy:  overrideActor(identity),
			Justification: justification,
		}); err != nil {
			a.internalError(w, "record policy override", err)
			return
		}
		if _, err := a.deps.Store.SetPolicyEvaluationStatus(r.Context(), store.SetPolicyEvaluationStatusParams{
			ID:     row.ID,
			Status: "PASSED",
		}); err != nil {
			a.internalError(w, "mark policy evaluation passed", err)
			return
		}
		if err := a.refreshCompliance(r.Context(), job); err != nil {
			a.internalError(w, "update workspace compliance", err)
			return
		}
		row, err = a.deps.Store.GetPolicyEvaluation(r.Context(), row.ID)
		if err != nil {
			a.internalError(w, "reload policy evaluation", err)
			return
		}
	}

	a.writePolicyCheck(r.Context(), w, http.StatusOK, row, "override", true)
}

// canOverridePolicy mirrors upstream validateUserCanOverridePolicy: a member of
// the override team configured on any policy set of the organization, or a team
// that may manage the workspace. The instance owner may always override.
func (a *API) canOverridePolicy(ctx context.Context, job store.Job, ws store.Workspace, identity *internalauth.Identity) (bool, error) {
	if a.isInstanceOwner(identity) {
		return true, nil
	}
	sets, err := a.deps.Store.ListPolicySetsByOrganization(ctx, job.OrganizationID)
	if err != nil {
		return false, err
	}
	for _, set := range sets {
		if set.OverrideTeam != nil && *set.OverrideTeam != "" && slices.Contains(identity.Groups, *set.OverrideTeam) {
			return true, nil
		}
	}
	access, err := rbac.ResolveOrganization(ctx, a.deps.Store, job.OrganizationID, identity.Groups)
	if err != nil {
		return false, err
	}
	return access.Member && access.Permissions.ManageWorkspace, nil
}

// policyCanOverride answers the UI's permissions.can-override flag. A caller
// authenticated by the shared or an internal token has no user identity, so the
// action is offered only to a real user.
func (a *API) policyCanOverride(ctx context.Context, job store.Job, ws store.Workspace) bool {
	identity, ok := internalauth.IdentityFromContext(ctx)
	if !ok {
		return false
	}
	allowed, err := a.canOverridePolicy(ctx, job, ws, identity)
	if err != nil {
		a.deps.Logger.Warn("could not resolve policy override permission", "job_id", job.ID, "error", err)
		return false
	}
	return allowed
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

// refreshCompliance recomputes the workspace status from the run's evaluations
// after an override, so the Settings > Policies badge matches the run.
func (a *API) refreshCompliance(ctx context.Context, job store.Job) error {
	rows, err := a.deps.Store.ListPolicyEvaluationsByJob(ctx, job.ID)
	if err != nil {
		return err
	}
	status := "COMPLIANT"
	if policy.BlockingReason(rows) != "" {
		status = "NON_COMPLIANT"
	}
	return a.deps.Store.UpdateWorkspacePolicyCompliance(ctx, store.UpdateWorkspacePolicyComplianceParams{
		ID:                     job.WorkspaceID,
		PolicyComplianceStatus: status,
	})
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

func overrideActor(identity *internalauth.Identity) string {
	switch {
	case identity == nil:
		return "cli-user"
	case identity.Email != "":
		return identity.Email
	case identity.Name != "":
		return identity.Name
	default:
		return "cli-user"
	}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
