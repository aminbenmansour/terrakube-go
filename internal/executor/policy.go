package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/notification"
	"github.com/aminbenmansour/terrakube-go/internal/opabinary"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// Policy evaluation mirrors upstream's OPA boundary: every policy set attached
// to the workspace (globally, by project, by tag or directly) is evaluated
// against the plan JSON, exemptions are applied, and the aggregate is stored on
// one policy_evaluation row per plan step.
const (
	opaTimeout          = 120 * time.Second
	policyEvaluationDir = ".terrakube-policies"

	enforcementAdvisory = "ADVISORY"
	enforcementSoft     = "SOFT_MANDATORY"
	enforcementHard     = "HARD_MANDATORY"

	evaluationPassed          = "PASSED"
	evaluationFailed          = "FAILED"
	evaluationWaitingApproval = "WAITING_APPROVAL"
	evaluationWarning         = "WARNING"
)

type policyViolation struct {
	RuleID           string `json:"ruleId"`
	Address          string `json:"address"`
	Message          string `json:"message"`
	Status           string `json:"status"`
	TicketReference  string `json:"ticketReference,omitempty"`
	Justification    string `json:"justification,omitempty"`
	ExemptionExpires string `json:"expiresAt,omitempty"`
}

type policyResult struct {
	PolicySetID             string            `json:"policySetId"`
	PolicySetName           string            `json:"policySetName"`
	EnforcementLevel        string            `json:"enforcementLevel"`
	ShadowEnforcementLevel  string            `json:"shadowEnforcementLevel,omitempty"`
	Status                  string            `json:"status"`
	PassedRules             int32             `json:"passedRules"`
	WarningRules            int32             `json:"warningRules"`
	SoftMandatoryViolations int32             `json:"softMandatoryViolations"`
	HardMandatoryViolations int32             `json:"hardMandatoryViolations"`
	ShadowHardViolations    int32             `json:"shadowHardViolations"`
	ShadowSoftViolations    int32             `json:"shadowSoftViolations"`
	Violations              []policyViolation `json:"violations,omitempty"`
	ExemptedViolations      []policyViolation `json:"exemptedViolations,omitempty"`
}

type policySummary struct {
	passed, warnings, soft, hard, shadowHard, shadowSoft int32
	results                                              []policyResult
}

// evaluatePolicies runs every policy set attached to the workspace. It returns
// a summary of zero results when nothing is attached, so callers can treat
// "no policies" as a pass.
func (e *Executor) evaluatePolicies(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, runDir string, env []string, binary string, sink *logSink) (policySummary, error) {
	sets, exemptions, err := e.resolvePolicySets(ctx, job, ws)
	if err != nil {
		return policySummary{}, err
	}
	if len(sets) == 0 {
		return policySummary{}, nil
	}

	planJSON, err := e.planJSON(ctx, runDir, env, binary)
	if err != nil {
		return policySummary{}, err
	}

	summary, err := e.evaluatePolicySets(ctx, job, ws, step, runDir, sets, exemptions, planJSON, sink)
	if err != nil {
		return summary, err
	}
	e.notifyPolicyViolations(ctx, job, ws, sets, summary, "waitingApproval")
	return summary, nil
}

// resolvePolicySets returns the policy sets and exemptions that apply to the
// workspace. A workspace with no sets needs no plan JSON and no evaluation.
func (e *Executor) resolvePolicySets(ctx context.Context, job store.Job, ws store.Workspace) ([]store.PolicySet, []store.PolicyExemption, error) {
	sets, err := e.deps.Store.ListPolicySetsForWorkspace(ctx, store.ListPolicySetsForWorkspaceParams{
		OrganizationID: job.OrganizationID,
		WorkspaceID:    &job.WorkspaceID,
		ProjectID:      ws.ProjectID,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("resolve policy sets: %w", err)
	}
	if len(sets) == 0 {
		return nil, nil, nil
	}

	exemptions, err := e.deps.Store.ListActivePolicyExemptions(ctx, store.ListActivePolicyExemptionsParams{
		OrganizationID: job.OrganizationID,
		WorkspaceID:    &job.WorkspaceID,
		ProjectID:      ws.ProjectID,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("resolve policy exemptions: %w", err)
	}
	return sets, exemptions, nil
}

// evaluatePolicySets runs every resolved set against planJSON and records the
// aggregate evaluation. Drift evaluation calls it with the archived plan JSON.
func (e *Executor) evaluatePolicySets(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, runDir string, sets []store.PolicySet, exemptions []store.PolicyExemption, planJSON []byte, sink *logSink) (policySummary, error) {
	sink.WriteString(fmt.Sprintf("Evaluating %d policy set(s)\n", len(sets)))
	var summary policySummary
	for _, set := range sets {
		result := e.evaluatePolicySet(ctx, set, exemptions, runDir, planJSON, sink)
		summary.results = append(summary.results, result)
		summary.passed += result.PassedRules
		summary.warnings += result.WarningRules
		summary.soft += result.SoftMandatoryViolations
		summary.hard += result.HardMandatoryViolations
		summary.shadowHard += result.ShadowHardViolations
		summary.shadowSoft += result.ShadowSoftViolations
	}

	if err := e.recordPolicyEvaluation(ctx, job, step, summary, sink); err != nil {
		return summary, err
	}
	return summary, nil
}

// notifyPolicyViolations enqueues one notification per policy set with a
// blocking violation, mirroring upstream's PolicyNotificationService. The row
// carries the status the run took (waitingApproval for a plan, failed or
// completed for a drift evaluation); a run that never reaches waitingApproval
// has a speculative-plan row suppressed by the dispatcher's false-alarm guard.
// Delivery is best effort: a notification failure never fails the run.
func (e *Executor) notifyPolicyViolations(ctx context.Context, job store.Job, ws store.Workspace, sets []store.PolicySet, summary policySummary, status string) {
	if summary.hard == 0 && summary.soft == 0 {
		return
	}
	if status == "waitingApproval" && e.isSpeculative(ctx, job) {
		// A speculative plan finishes without an approval step, so nothing is
		// waiting for review.
		return
	}
	reason := fmt.Sprintf("Job %d produced %d hard violations and %d soft violations requiring review.",
		job.ID, summary.hard, summary.soft)
	base := strings.TrimRight(e.deps.PublicURL, "/")
	workspaceURL := fmt.Sprintf("%s/organizations/%s/workspaces/%s", base, job.OrganizationID, ws.ID)
	runURL := fmt.Sprintf("%s/runs/%d", workspaceURL, job.ID)

	byID := make(map[string]store.PolicySet, len(sets))
	for _, set := range sets {
		byID[set.ID] = set
	}
	var organization *store.Organization
	for _, result := range summary.results {
		if result.HardMandatoryViolations == 0 && result.SoftMandatoryViolations == 0 {
			continue
		}
		set, ok := byID[result.PolicySetID]
		if !ok || set.NotificationConfigurationID == nil || *set.NotificationConfigurationID == "" {
			continue
		}
		config, err := e.deps.Store.GetNotificationConfiguration(ctx, *set.NotificationConfigurationID)
		if err != nil {
			e.deps.Logger.Warn("could not read policy notification configuration", "job_id", job.ID, "error", err)
			continue
		}
		if organization == nil {
			loaded, err := e.deps.Store.GetOrganization(ctx, job.OrganizationID)
			if err != nil {
				e.deps.Logger.Warn("could not read organization for policy notification", "job_id", job.ID, "error", err)
				return
			}
			organization = &loaded
		}
		payload, err := notification.BuildPayload(config.ChannelType, notification.Context{
			OrganizationName:  organization.Name,
			WorkspaceName:     ws.Name,
			JobID:             job.ID,
			Status:            status,
			RunURL:            runURL,
			CommitID:          derefString(job.CommitID),
			FailureReason:     reason,
			ConfigurationName: config.Name,
			WorkspaceURL:      workspaceURL,
			MessageStyle:      notification.StyleDetailed,
		})
		if err != nil {
			e.deps.Logger.Warn("could not render policy notification", "job_id", job.ID, "error", err)
			continue
		}
		if err := e.deps.Store.InsertNotificationOutbox(ctx, store.InsertNotificationOutboxParams{
			ID:              uuid.NewString(),
			JobID:           job.ID,
			ConfigurationID: config.ID,
			Payload:         &payload,
			JobStatus:       &status,
			CreatedBy:       stringPointer("policy"),
		}); err != nil {
			e.deps.Logger.Warn("could not enqueue policy notification", "job_id", job.ID, "error", err)
		}
	}
}

// planJSON renders the saved plan as JSON for OPA's input.
func (e *Executor) planJSON(ctx context.Context, runDir string, env []string, binary string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, binary, "show", "-json", planFileName)
	cmd.Dir = runDir
	cmd.Env = append(baseEnvironment(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("render plan as JSON: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// evaluatePolicySet clones the set's repository, runs the OPA query and folds
// exemptions and the enforcement level into one result. Any failure is a hard
// violation so a broken policy engine fails closed.
func (e *Executor) evaluatePolicySet(ctx context.Context, set store.PolicySet, exemptions []store.PolicyExemption, runDir string, planJSON []byte, sink *logSink) policyResult {
	result := policyResult{
		PolicySetID:            set.ID,
		PolicySetName:          set.Name,
		EnforcementLevel:       set.EnforcementLevel,
		ShadowEnforcementLevel: derefString(set.ShadowEnforcementLevel),
	}
	if result.EnforcementLevel == "" {
		result.EnforcementLevel = enforcementHard
	}
	sink.WriteString(fmt.Sprintf("Checking policy set %s (level: %s)\n", set.Name, result.EnforcementLevel))

	output, err := e.runOPA(ctx, set, runDir, planJSON)
	if err != nil {
		result.Status = evaluationFailed
		result.HardMandatoryViolations = 1
		result.Violations = []policyViolation{{
			RuleID:  "opa_process_error",
			Address: set.Name,
			Message: err.Error(),
			Status:  "FAILED",
		}}
		sink.WriteString(fmt.Sprintf("[ERROR] Policy set %s failed to evaluate: %v\n", set.Name, err))
		return result
	}

	deny, soft, warn, err := parseOPAResult(output)
	if err != nil {
		result.Status = evaluationFailed
		result.HardMandatoryViolations = 1
		result.Violations = []policyViolation{{
			RuleID:  "opa_parse_error",
			Address: set.Name,
			Message: err.Error(),
			Status:  "FAILED",
		}}
		sink.WriteString(fmt.Sprintf("[ERROR] Policy set %s returned an unreadable result: %v\n", set.Name, err))
		return result
	}

	applyPolicyExemptions(&result, set.ID, deny, soft, warn, exemptions, sink)
	finalizePolicyResult(&result, set.EnforcementLevel, derefString(set.ShadowEnforcementLevel), sink)
	return result
}

// runOPA evaluates data.terraform.analysis against the bundle directory. A
// repository is cloned first; without one the workspace's folder is the bundle.
func (e *Executor) runOPA(ctx context.Context, set store.PolicySet, runDir string, planJSON []byte) ([]byte, error) {
	bundleDir, cleanup, err := e.policyBundle(ctx, set, runDir)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	opa := e.deps.OPA
	if opa == "" {
		resolved, err := opabinary.Resolve(ctx, e.deps.Storage, e.deps.Logger, derefString(set.OpaVersion))
		if err != nil {
			// A deployment that predates the versioned cache may still have opa
			// on PATH; a missing binary then reports itself on exec.
			e.deps.Logger.Warn("could not resolve the OPA binary; using opa on PATH",
				"policy_set_id", set.ID, "error", err)
			opa = "opa"
		} else {
			opa = resolved
		}
	}

	args := []string{"eval", "--data", bundleDir}
	if lib := policyLibDir(bundleDir); lib != "" {
		args = append(args, "--data", lib)
	}
	inputs, cleanupInputs, err := e.policyInputs(ctx, set)
	if err != nil {
		return nil, err
	}
	defer cleanupInputs()
	if inputs != "" {
		args = append(args, "--data", inputs)
	}

	planFile := filepath.Join(os.TempDir(), fmt.Sprintf("terrakube-plan-%s.json", uuid.NewString()))
	if err := os.WriteFile(planFile, planJSON, 0o600); err != nil {
		return nil, err
	}
	defer os.Remove(planFile)

	args = append(args, "--input", planFile, "--format", "json", "data.terraform.analysis")
	opaCtx, cancel := context.WithTimeout(ctx, opaTimeout)
	defer cancel()
	cmd := exec.CommandContext(opaCtx, opa, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return nil, errors.New(message)
	}
	return stdout.Bytes(), nil
}

// policyBundle returns the directory OPA reads and a cleanup for a clone.
func (e *Executor) policyBundle(ctx context.Context, set store.PolicySet, runDir string) (string, func(), error) {
	folder := derefString(set.Folder)
	if folder == "" {
		folder = "/"
	}

	if derefString(set.Repository) == "" {
		dir, err := confinedDir(runDir, folder)
		if err != nil {
			return "", func() {}, err
		}
		return dir, func() {}, nil
	}

	cloneDir, err := os.MkdirTemp(filepath.Join(runDir, policyEvaluationDir), "policy-"+set.ID+"-")
	if err != nil {
		if mkErr := os.MkdirAll(filepath.Join(runDir, policyEvaluationDir), 0o750); mkErr != nil {
			return "", func() {}, mkErr
		}
		if cloneDir, err = os.MkdirTemp(filepath.Join(runDir, policyEvaluationDir), "policy-"+set.ID+"-"); err != nil {
			return "", func() {}, err
		}
	}
	cleanup := func() { _ = os.RemoveAll(cloneDir) }

	repository := derefString(set.Repository)
	branch := derefString(set.Branch)
	if branch == "" {
		branch = "main"
	}
	repository = e.authenticatedRepository(ctx, set, repository)

	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", "--branch", branch, "--", repository, cloneDir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("clone policy repository: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	dir, err := confinedDir(cloneDir, folder)
	if err != nil {
		cleanup()
		return "", func() {}, err
	}
	return dir, cleanup, nil
}

// authenticatedRepository adds the VCS token to an https URL the way upstream's
// credential providers do. Non-https repositories are cloned unchanged.
func (e *Executor) authenticatedRepository(ctx context.Context, set store.PolicySet, repository string) string {
	if set.VcsID == nil || !strings.HasPrefix(repository, "https://") {
		return repository
	}
	vcs, err := e.deps.Store.GetVCS(ctx, *set.VcsID)
	if err != nil || vcs.AccessToken == nil || *vcs.AccessToken == "" {
		return repository
	}
	user := "x-access-token"
	switch strings.ToUpper(vcs.VcsType) {
	case "GITLAB":
		user = "oauth2"
	case "BITBUCKET":
		user = "x-token-auth"
	case "AZURE_DEVOPS":
		user = "dummy"
	}
	return strings.Replace(repository, "https://", fmt.Sprintf("https://%s:%s@", user, *vcs.AccessToken), 1)
}

// policyInputs writes the policy set's parameters as an OPA data file under
// terrakube.inputs, which is where policy authors read them from.
func (e *Executor) policyInputs(ctx context.Context, set store.PolicySet) (string, func(), error) {
	params, err := e.deps.Store.ListPolicySetParameters(ctx, set.ID)
	if err != nil || len(params) == 0 {
		return "", func() {}, err
	}
	inputs := make(map[string]any, len(params))
	for _, param := range params {
		var value any
		if err := json.Unmarshal([]byte(param.ParameterValue), &value); err != nil {
			value = param.ParameterValue
		}
		inputs[param.ParameterKey] = value
	}
	document, err := json.Marshal(map[string]any{"terrakube": map[string]any{"inputs": inputs}})
	if err != nil {
		return "", func() {}, err
	}
	file, err := os.CreateTemp("", "terrakube-policy-inputs-*.json")
	if err != nil {
		return "", func() {}, err
	}
	if _, err := file.Write(document); err != nil {
		file.Close()
		os.Remove(file.Name())
		return "", func() {}, err
	}
	file.Close()
	return file.Name(), func() { _ = os.Remove(file.Name()) }, nil
}

// parseOPAResult reads the deny, soft_mandatory and warn arrays from
// `opa eval ... data.terraform.analysis`.
func parseOPAResult(output []byte) (deny, soft, warn []policyViolation, err error) {
	var document struct {
		Result []struct {
			Expressions []struct {
				Value json.RawMessage `json:"value"`
			} `json:"expressions"`
		} `json:"result"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(output, &document); err != nil {
		return nil, nil, nil, err
	}
	if len(document.Errors) > 0 {
		return nil, nil, nil, errors.New(document.Errors[0].Message)
	}
	if len(document.Result) == 0 || len(document.Result[0].Expressions) == 0 {
		return nil, nil, nil, nil
	}
	var value struct {
		Deny          []json.RawMessage `json:"deny"`
		SoftMandatory []json.RawMessage `json:"soft_mandatory"`
		Warn          []json.RawMessage `json:"warn"`
	}
	if err := json.Unmarshal(document.Result[0].Expressions[0].Value, &value); err != nil {
		return nil, nil, nil, err
	}
	return parseViolations(value.Deny), parseViolations(value.SoftMandatory), parseViolations(value.Warn), nil
}

func parseViolations(items []json.RawMessage) []policyViolation {
	violations := make([]policyViolation, 0, len(items))
	for _, item := range items {
		var text string
		if err := json.Unmarshal(item, &text); err == nil {
			violations = append(violations, policyViolation{RuleID: "policy_rule", Address: "global", Message: text, Status: "FAILED"})
			continue
		}
		var object struct {
			Message  string `json:"msg"`
			Message2 string `json:"message"`
			RuleID   string `json:"rule_id"`
			RuleID2  string `json:"ruleId"`
			Resource string `json:"resource"`
			Address  string `json:"address"`
		}
		if err := json.Unmarshal(item, &object); err != nil {
			violations = append(violations, policyViolation{RuleID: "policy_rule", Address: "global", Message: string(item), Status: "FAILED"})
			continue
		}
		violation := policyViolation{Status: "FAILED", Message: object.Message, RuleID: object.RuleID, Address: object.Resource}
		if violation.Message == "" {
			violation.Message = object.Message2
		}
		if violation.RuleID == "" {
			violation.RuleID = object.RuleID2
		}
		if violation.RuleID == "" {
			violation.RuleID = "policy_rule"
		}
		if violation.Address == "" {
			violation.Address = object.Address
		}
		if violation.Address == "" {
			violation.Address = "resource"
		}
		violations = append(violations, violation)
	}
	return violations
}

// applyPolicyExemptions removes violations that an active exemption covers and
// keeps them in the result for the UI.
func applyPolicyExemptions(result *policyResult, policySetID string, deny, soft, warn []policyViolation, exemptions []store.PolicyExemption, sink *logSink) {
	now := time.Now()
	exempted := func(violation policyViolation) bool {
		for _, exemption := range exemptions {
			if exemption.PolicySetID != policySetID || exemption.RuleID != violation.RuleID {
				continue
			}
			if exemption.ExpiresAt.Valid && exemption.ExpiresAt.Time.Before(now) {
				continue
			}
			violation.Status = "EXEMPTED"
			violation.TicketReference = exemption.TicketReference
			violation.Justification = exemption.Justification
			result.ExemptedViolations = append(result.ExemptedViolations, violation)
			sink.WriteString(fmt.Sprintf("[EXEMPTED] Rule %s bypassed on %s (ticket %s)\n", violation.RuleID, violation.Address, exemption.TicketReference))
			return true
		}
		return false
	}

	for _, violation := range append(deny, append(soft, warn...)...) {
		if exempted(violation) {
			continue
		}
		if violation.Status == "" {
			violation.Status = "FAILED"
		}
		result.Violations = append(result.Violations, violation)
	}
	// Warnings stay warnings; deny and soft_mandatory are both blocking until
	// the enforcement level decides how.
	for i := range result.Violations {
		for _, warning := range warn {
			if warning.RuleID == result.Violations[i].RuleID && warning.Address == result.Violations[i].Address {
				result.Violations[i].Status = "WARNING"
			}
		}
	}
}

// finalizePolicyResult applies the enforcement level, exactly as upstream's
// finalizeResultStatus does.
func finalizePolicyResult(result *policyResult, enforcementLevel, shadowEnforcementLevel string, sink *logSink) {
	for _, violation := range result.Violations {
		switch violation.Status {
		case "WARNING":
			sink.WriteString(fmt.Sprintf("[WARN] Rule %s on %s: %s\n", violation.RuleID, violation.Address, violation.Message))
		case "SOFT_MANDATORY":
			sink.WriteString(fmt.Sprintf("[SOFT_MANDATORY] Rule %s on %s: %s\n", violation.RuleID, violation.Address, violation.Message))
		default:
			sink.WriteString(fmt.Sprintf("[DENY] Rule %s on %s: %s\n", violation.RuleID, violation.Address, violation.Message))
		}
	}

	var hard, soft, warning int32
	switch strings.ToUpper(enforcementLevel) {
	case enforcementAdvisory:
		for i := range result.Violations {
			result.Violations[i].Status = "WARNING"
		}
		warning = int32(len(result.Violations))
	case enforcementSoft:
		for _, violation := range result.Violations {
			if violation.Status == "WARNING" {
				warning++
			} else {
				soft++
			}
		}
	default:
		for _, violation := range result.Violations {
			if violation.Status == "WARNING" {
				warning++
			} else {
				hard++
			}
		}
	}

	if shadowEnforcementLevel != "" {
		var nonWarning int32
		for _, violation := range result.Violations {
			if violation.Status != "WARNING" {
				nonWarning++
			}
		}
		switch strings.ToUpper(shadowEnforcementLevel) {
		case enforcementHard:
			result.ShadowHardViolations = nonWarning
		case enforcementSoft:
			result.ShadowSoftViolations = nonWarning
		}
	}

	if hard == 0 && soft == 0 && warning == 0 {
		result.PassedRules = 1
	}
	result.HardMandatoryViolations = hard
	result.SoftMandatoryViolations = soft
	result.WarningRules = warning
	switch {
	case hard > 0:
		result.Status = evaluationFailed
	case soft > 0:
		result.Status = evaluationWaitingApproval
	case warning > 0:
		result.Status = evaluationWarning
	default:
		result.Status = evaluationPassed
	}
}

// recordPolicyEvaluation upserts the aggregate row, archives the per-set JSON
// and updates the workspace compliance status.
func (e *Executor) recordPolicyEvaluation(ctx context.Context, job store.Job, step store.Step, summary policySummary, sink *logSink) error {
	status := evaluationPassed
	switch {
	case summary.hard > 0:
		status = evaluationFailed
	case summary.soft > 0:
		status = evaluationWaitingApproval
	case summary.warnings > 0:
		status = evaluationWarning
	}

	var storageURI *string
	if e.deps.Storage != nil {
		key := fmt.Sprintf("policy-evaluations/%d/violations.json", job.ID)
		document, err := json.Marshal(summary.results)
		if err != nil {
			return fmt.Errorf("encode policy violations: %w", err)
		}
		if err := e.deps.Storage.Put(ctx, key, bytes.NewReader(document), int64(len(document)), "application/json"); err != nil {
			e.deps.Logger.Warn("could not archive policy violations", "job_id", job.ID, "error", err)
		} else {
			storageURI = &key
		}
	}

	if _, err := e.deps.Store.UpsertPolicyEvaluation(ctx, store.UpsertPolicyEvaluationParams{
		ID:                      uuid.NewString(),
		JobID:                   job.ID,
		StepID:                  step.ID,
		Status:                  status,
		PassedRules:             summary.passed,
		WarningRules:            summary.warnings,
		SoftMandatoryViolations: summary.soft,
		HardMandatoryViolations: summary.hard,
		ShadowHardViolations:    summary.shadowHard,
		ShadowSoftViolations:    summary.shadowSoft,
		StorageUri:              storageURI,
		CreatedBy:               stringPointer("executor"),
	}); err != nil {
		return fmt.Errorf("save policy evaluation: %w", err)
	}

	compliance := "COMPLIANT"
	if summary.hard > 0 || summary.soft > 0 {
		compliance = "NON_COMPLIANT"
	}
	if err := e.deps.Store.UpdateWorkspacePolicyCompliance(ctx, store.UpdateWorkspacePolicyComplianceParams{
		ID:                     job.WorkspaceID,
		PolicyComplianceStatus: compliance,
	}); err != nil {
		return fmt.Errorf("update workspace compliance: %w", err)
	}

	if summary.hard > 0 || summary.soft > 0 {
		sink.WriteString(fmt.Sprintf("Policy check: %d hard, %d soft, %d advisory violation(s)\n", summary.hard, summary.soft, summary.warnings))
	} else {
		sink.WriteString("Policy check: all rules passed\n")
	}
	return nil
}

// policyNeedsOverride reports whether an apply must wait: a hard violation or
// an engine failure blocks outright, a soft violation until it is overridden.
// It mirrors upstream's PolicyApprovalGuard.
func (e *Executor) policyNeedsOverride(ctx context.Context, jobID int64) (bool, error) {
	evaluations, err := e.deps.Store.ListPolicyEvaluationsByJob(ctx, jobID)
	if err != nil {
		return false, err
	}
	for _, evaluation := range evaluations {
		if evaluation.HardMandatoryViolations > 0 {
			return true, nil
		}
		if evaluation.Status == evaluationFailed && evaluation.HardMandatoryViolations == 0 && evaluation.SoftMandatoryViolations == 0 {
			return true, nil
		}
		if evaluation.SoftMandatoryViolations > 0 && evaluation.OverrideID == nil {
			return true, nil
		}
	}
	return false, nil
}

// confinedDir resolves folder inside boundary and rejects traversal.
func confinedDir(boundary, folder string) (string, error) {
	base, err := filepath.Abs(boundary)
	if err != nil {
		return "", err
	}
	target, err := filepath.Abs(filepath.Join(base, folder))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("policy folder %q escapes the bundle directory", folder)
	}
	return target, nil
}

// policyLibDir finds the sibling lib directory upstream adds to --data.
func policyLibDir(bundleDir string) string {
	dir := filepath.Dir(bundleDir)
	for {
		lib := filepath.Join(dir, "lib")
		if info, err := os.Stat(lib); err == nil && info.IsDir() {
			return lib
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
