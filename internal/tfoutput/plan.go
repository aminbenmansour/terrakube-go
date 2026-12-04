package tfoutput

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// structuredPlanMarker is the placeholder upstream's executor stores under
// terrakubeUI for a step whose plan was rendered structurally. The UI only
// checks that the entry exists.
const structuredPlanMarker = `<div data-terrakube-structured-plan="true"></div>`

// planChange is one entry of planStructuredOutput, matching the shape the
// upstream executor builds from `terraform show -json`.
type planChange struct {
	Address          string   `json:"address,omitempty"`
	ModuleAddress    *string  `json:"moduleAddress"`
	ResourceType     string   `json:"resourceType,omitempty"`
	ResourceName     string   `json:"resourceName,omitempty"`
	Actions          []string `json:"actions"`
	Action           string   `json:"action"`
	Importing        any      `json:"importing,omitempty"`
	Before           any      `json:"before"`
	BeforeSensitive  any      `json:"beforeSensitive"`
	ChangedSensitive any      `json:"changedSensitive,omitempty"`
	After            any      `json:"after"`
	AfterSensitive   any      `json:"afterSensitive"`
	AfterUnknown     any      `json:"afterUnknown"`
	IsOutputChange   bool     `json:"isOutputChange,omitempty"`
}

type planDocument struct {
	ResourceChanges []planResourceChange     `json:"resource_changes"`
	OutputChanges   map[string]planChangeSet `json:"output_changes"`
	Diagnostics     []planDiagnostic         `json:"diagnostics"`
}

type planDiagnostic struct {
	Severity string               `json:"severity"`
	Summary  string               `json:"summary"`
	Detail   string               `json:"detail"`
	Range    *planDiagnosticRange `json:"range"`
}

type planDiagnosticRange struct {
	Filename string `json:"filename"`
	Start    *struct {
		Line *int `json:"line"`
	} `json:"start"`
}

// diagnostic is one entry of jobDiagnostics, matching the shape upstream's
// TerraformJsonEventParser builds from the live `-json` event stream. The
// archived plan JSON only carries the plan step's diagnostics, so a plan that
// failed before writing its plan file has none.
type diagnostic struct {
	Severity string `json:"severity"`
	Summary  string `json:"summary"`
	Detail   string `json:"detail,omitempty"`
	Location string `json:"location,omitempty"`
}

type planResourceChange struct {
	Address       string         `json:"address"`
	ModuleAddress *string        `json:"module_address"`
	Type          string         `json:"type"`
	Name          string         `json:"name"`
	Change        *planChangeSet `json:"change"`
}

type planChangeSet struct {
	Actions         []string `json:"actions"`
	Before          any      `json:"before"`
	After           any      `json:"after"`
	BeforeSensitive any      `json:"before_sensitive"`
	AfterSensitive  any      `json:"after_sensitive"`
	AfterUnknown    any      `json:"after_unknown"`
	Importing       any      `json:"importing"`
}

// buildPlan turns a `terraform show -json` document into the UI's structured
// plan entries and job diagnostics. No-op resource changes are dropped unless
// they are imports; output changes are appended after the resources.
func buildPlan(document []byte) ([]planChange, []diagnostic, error) {
	var plan planDocument
	if err := json.Unmarshal(document, &plan); err != nil {
		return nil, nil, fmt.Errorf("decode plan JSON: %w", err)
	}

	changes := make([]planChange, 0, len(plan.ResourceChanges)+len(plan.OutputChanges))
	for _, resource := range plan.ResourceChanges {
		if resource.Change == nil {
			continue
		}
		block := resource.Change
		action := normalizeAction(block.Actions)
		importing := block.Importing != nil
		if action == "no-op" && !importing {
			continue
		}
		if action == "no-op" && importing {
			action = "import"
		}

		beforeSensitive := normalizeResourceSensitivities(resource.Type, resource.Address, block.BeforeSensitive)
		afterSensitive := normalizeResourceSensitivities(resource.Type, resource.Address, block.AfterSensitive)
		change := planChange{
			Address:         resource.Address,
			ModuleAddress:   resource.ModuleAddress,
			ResourceType:    resource.Type,
			ResourceName:    resource.Name,
			Actions:         nonNilActions(block.Actions),
			Action:          action,
			Before:          sanitizeSensitiveValues(block.Before, beforeSensitive),
			BeforeSensitive: beforeSensitive,
			After:           sanitizeSensitiveValues(block.After, afterSensitive),
			AfterSensitive:  afterSensitive,
			AfterUnknown:    block.AfterUnknown,
		}
		if importing {
			change.Importing = block.Importing
		}
		if changed := collectChangedSensitivePaths(block.Before, block.After, beforeSensitive, afterSensitive); changed != nil {
			change.ChangedSensitive = changed
		}
		changes = append(changes, change)
	}

	outputNames := make([]string, 0, len(plan.OutputChanges))
	for name := range plan.OutputChanges {
		outputNames = append(outputNames, name)
	}
	sort.Strings(outputNames)
	for _, name := range outputNames {
		block := plan.OutputChanges[name]
		action := normalizeAction(block.Actions)
		if action == "no-op" {
			continue
		}
		change := planChange{
			Address:         name,
			ResourceType:    "output",
			ResourceName:    name,
			Actions:         nonNilActions(block.Actions),
			Action:          action,
			Before:          sanitizeSensitiveValues(block.Before, block.BeforeSensitive),
			BeforeSensitive: block.BeforeSensitive,
			After:           sanitizeSensitiveValues(block.After, block.AfterSensitive),
			AfterSensitive:  block.AfterSensitive,
			AfterUnknown:    block.AfterUnknown,
			IsOutputChange:  true,
		}
		if changed := collectChangedSensitivePaths(block.Before, block.After, block.BeforeSensitive, block.AfterSensitive); changed != nil {
			change.ChangedSensitive = changed
		}
		changes = append(changes, change)
	}
	return changes, buildDiagnostics(plan.Diagnostics), nil
}

// buildDiagnostics keeps the severities the UI renders and turns a diagnostic's
// source range into the "file:line" location it uses to tell unaddressed
// warnings apart.
func buildDiagnostics(entries []planDiagnostic) []diagnostic {
	diagnostics := make([]diagnostic, 0, len(entries))
	for _, entry := range entries {
		if entry.Severity != "error" && entry.Severity != "warning" {
			continue
		}
		if entry.Summary == "" {
			continue
		}
		item := diagnostic{Severity: entry.Severity, Summary: entry.Summary, Detail: entry.Detail}
		if entry.Range != nil && entry.Range.Filename != "" {
			item.Location = entry.Range.Filename
			if entry.Range.Start != nil && entry.Range.Start.Line != nil {
				item.Location = fmt.Sprintf("%s:%d", entry.Range.Filename, *entry.Range.Start.Line)
			}
		}
		diagnostics = append(diagnostics, item)
	}
	return diagnostics
}

func nonNilActions(actions []string) []string {
	if actions == nil {
		return []string{}
	}
	return actions
}

func normalizeAction(actions []string) string {
	switch {
	case contains(actions, "delete") && contains(actions, "create"):
		return "replace"
	case contains(actions, "create"):
		return "create"
	case contains(actions, "delete"):
		return "delete"
	case contains(actions, "update"):
		return "update"
	case contains(actions, "read"):
		return "read"
	case contains(actions, "import"):
		return "import"
	case contains(actions, "no-op"):
		return "no-op"
	}
	if len(actions) > 0 {
		return actions[0]
	}
	return "unknown"
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// sanitizeSensitiveValues replaces every value the plan marks sensitive with
// null. The sensitivity metadata is still returned so the UI can label the
// field instead of showing a value.
func sanitizeSensitiveValues(value, sensitive any) any {
	if sensitive == true {
		return nil
	}
	switch typed := value.(type) {
	case map[string]any:
		sensitiveMap, _ := sensitive.(map[string]any)
		sanitized := make(map[string]any, len(typed))
		for key, entry := range typed {
			sanitized[key] = sanitizeSensitiveValues(entry, sensitiveMap[key])
		}
		return sanitized
	case []any:
		sensitiveList, _ := sensitive.([]any)
		sanitized := make([]any, len(typed))
		for index, entry := range typed {
			var metadata any
			if index < len(sensitiveList) {
				metadata = sensitiveList[index]
			}
			sanitized[index] = sanitizeSensitiveValues(entry, metadata)
		}
		return sanitized
	}
	return value
}

// normalizeResourceSensitivities propagates terraform_data's input sensitivity
// to output, as upstream does for dynamic resources.
func normalizeResourceSensitivities(resourceType, address string, sensitive any) any {
	sensitiveMap, ok := sensitive.(map[string]any)
	if !ok {
		return sensitive
	}
	normalized := make(map[string]any, len(sensitiveMap))
	for key, value := range sensitiveMap {
		normalized[key] = value
	}
	if resourceType != "terraform_data" && !strings.Contains(address, "terraform_data.") {
		return normalized
	}
	input := normalized["input"]
	output, outputSet := normalized["output"]
	outputEmpty := !outputSet || output == nil
	if list, ok := output.([]any); ok && len(list) == 0 {
		outputEmpty = true
	}
	if m, ok := output.(map[string]any); ok && len(m) == 0 {
		outputEmpty = true
	}
	if input != nil && input != false && outputEmpty {
		normalized["output"] = input
	}
	return normalized
}

// collectChangedSensitivePaths returns true for a changed sensitive leaf, or a
// map/list mirroring the changed sensitive children, so the UI can show only
// the secrets that actually changed.
func collectChangedSensitivePaths(before, after, beforeSensitive, afterSensitive any) any {
	if beforeSensitive == true || afterSensitive == true {
		if reflect.DeepEqual(before, after) {
			return nil
		}
		return true
	}

	beforeMap, beforeIsMap := before.(map[string]any)
	afterMap, afterIsMap := after.(map[string]any)
	beforeSensitiveMap, beforeSensitiveIsMap := beforeSensitive.(map[string]any)
	afterSensitiveMap, afterSensitiveIsMap := afterSensitive.(map[string]any)
	if beforeIsMap || afterIsMap || beforeSensitiveIsMap || afterSensitiveIsMap {
		keys := map[string]struct{}{}
		for key := range beforeMap {
			keys[key] = struct{}{}
		}
		for key := range afterMap {
			keys[key] = struct{}{}
		}
		for key := range beforeSensitiveMap {
			keys[key] = struct{}{}
		}
		for key := range afterSensitiveMap {
			keys[key] = struct{}{}
		}
		changed := make(map[string]any)
		for key := range keys {
			if child := collectChangedSensitivePaths(beforeMap[key], afterMap[key], beforeSensitiveMap[key], afterSensitiveMap[key]); child != nil {
				changed[key] = child
			}
		}
		if len(changed) == 0 {
			return nil
		}
		return changed
	}

	beforeList, beforeIsList := before.([]any)
	afterList, afterIsList := after.([]any)
	beforeSensitiveList, beforeSensitiveIsList := beforeSensitive.([]any)
	afterSensitiveList, afterSensitiveIsList := afterSensitive.([]any)
	if beforeIsList || afterIsList || beforeSensitiveIsList || afterSensitiveIsList {
		maxLength := max(len(beforeList), len(afterList), len(beforeSensitiveList), len(afterSensitiveList))
		changed := make([]any, maxLength)
		hasChanges := false
		for index := 0; index < maxLength; index++ {
			changed[index] = collectChangedSensitivePaths(
				listValue(beforeList, index),
				listValue(afterList, index),
				listValue(beforeSensitiveList, index),
				listValue(afterSensitiveList, index))
			if changed[index] != nil {
				hasChanges = true
			}
		}
		if !hasChanges {
			return nil
		}
		return changed
	}
	return nil
}

func listValue(values []any, index int) any {
	if index >= len(values) {
		return nil
	}
	return values[index]
}
