package tfe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Run variables arrive as {"key": "name", "value": "<HCL literal>"}, the shape
// the Terraform/OpenTofu CLI sends for its -var, -var-file and TF_VAR_ inputs.
// Upstream's CliRunVariables validates them; the literal is kept as received and
// parsed by Terraform when the run executes.
//
// shortcut: only the name, the emptiness, the NUL and the size are checked, not
// the HCL literal itself. A malformed literal reaches Terraform, which refuses
// the run with its own error; upgrade to a literal parser if the API must reject
// it before dispatch.
type runVariable struct {
	Key   string  `json:"key"`
	Value *string `json:"value"`
}

const (
	maxRunVariables      = 100
	maxRunVariablesBytes = 64 << 10
)

var runVariableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

// parseRunVariables validates the run's variables and returns the non-null
// literals in request order. An empty value, a duplicate or an invalid name is
// an error; a literal "null" leaves the workspace value in place, as upstream
// does.
func parseRunVariables(entries []runVariable) (map[string]string, error) {
	if len(entries) == 0 {
		return nil, nil
	}
	if len(entries) > maxRunVariables {
		return nil, fmt.Errorf("at most %d job variables are allowed", maxRunVariables)
	}
	variables := make(map[string]string, len(entries))
	for _, entry := range entries {
		if entry.Value == nil {
			return nil, errors.New("each run variable needs a string key and a string value")
		}
		if !runVariableName.MatchString(entry.Key) {
			return nil, errors.New("run variable names must be valid Terraform variable names")
		}
		if strings.HasPrefix(entry.Key, "TF_VAR_") {
			return nil, errors.New("job variable names must not start with TF_VAR_, give the Terraform variable name itself")
		}
		if _, dup := variables[entry.Key]; dup {
			return nil, fmt.Errorf("run variable %q is given more than once", entry.Key)
		}
		literal := strings.TrimSpace(*entry.Value)
		if literal == "" {
			return nil, fmt.Errorf("run variable %q has an empty value", entry.Key)
		}
		if strings.ContainsRune(literal, 0) {
			return nil, fmt.Errorf("run variable %q must not contain NUL characters", entry.Key)
		}
		if literal == "null" {
			continue
		}
		variables[entry.Key] = literal
	}
	if len(variables) == 0 {
		return nil, nil
	}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(variables); err != nil {
		return nil, errors.New("could not encode the run variables")
	}
	if encoded.Len() > maxRunVariablesBytes {
		return nil, errors.New("run variables exceed 64 KiB once encoded as JSON")
	}
	return variables, nil
}

// runVariableNames is the JSON list of names stored on the job for the run
// details; values never leave the encrypted column.
func runVariableNames(variables map[string]string) string {
	names := make([]string, 0, len(variables))
	for name := range variables {
		names = append(names, name)
	}
	sort.Strings(names)
	encoded, _ := json.Marshal(names)
	return string(encoded)
}

// runVariablesJSON is the encrypted map stored on the job.
func runVariablesJSON(variables map[string]string) (string, error) {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(variables); err != nil {
		return "", errors.New("could not encode the run variables")
	}
	return strings.TrimSuffix(encoded.String(), "\n"), nil
}
