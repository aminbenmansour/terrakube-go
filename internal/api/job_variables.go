package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
)

const (
	maxJobVariables          = 100
	maxJobVariablesJSONBytes = 64 << 10
)

var jobVariableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

// parseJobVariables validates and encodes the create-only variables map
// upstream's JobVariablesHook stores, returning the JSON payload and the
// sorted names. Error messages match upstream and never include a value.
func parseJobVariables(variables map[string]any) (payload string, names string, err error) {
	if len(variables) > maxJobVariables {
		return "", "", errors.New("At most 100 job variables are allowed")
	}
	clean := make(map[string]string, len(variables))
	for key, raw := range variables {
		value, ok := raw.(string)
		if !ok || !jobVariableName.MatchString(key) || strings.IndexByte(value, 0) >= 0 {
			return "", "", errors.New("Job variables require valid Terraform names and string values without NUL characters")
		}
		if strings.HasPrefix(key, "TF_VAR_") {
			return "", "", errors.New("Job variable names must not start with TF_VAR_, give the Terraform variable name itself")
		}
		clean[key] = value
	}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(clean); err != nil {
		return "", "", errors.New("Could not encode job variables")
	}
	payload = strings.TrimSuffix(encoded.String(), "\n")
	if len(payload) > maxJobVariablesJSONBytes {
		return "", "", errors.New("Job variables exceed 64 KiB once encoded as JSON")
	}
	list := make([]string, 0, len(clean))
	for name := range clean {
		list = append(list, name)
	}
	sort.Strings(list)
	encodedNames, err := json.Marshal(list)
	if err != nil {
		return "", "", errors.New("Could not encode job variables")
	}
	return payload, string(encodedNames), nil
}
