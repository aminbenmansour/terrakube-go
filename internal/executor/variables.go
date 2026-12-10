package executor

import (
	"encoding/json"
	"errors"
	"sort"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// variablesFromJob decodes the map stored on the job. The API keeps it
// encrypted; the store wrapper hands the executor the plaintext JSON.
func variablesFromJob(job store.Job) (map[string]string, error) {
	if job.EncryptedVariables == nil || *job.EncryptedVariables == "" {
		return nil, nil
	}
	var variables map[string]string
	if err := json.Unmarshal([]byte(*job.EncryptedVariables), &variables); err != nil {
		// The message never carries a value.
		return nil, errors.New("could not read the job variables")
	}
	return variables, nil
}

// applyJobVariables drops the workspace variable of a name the run overrides,
// and returns its value as a TF_VAR_ environment entry unless the run's values
// are arguments.
func applyJobVariables(job store.Job, env []string) ([]string, error) {
	variables, err := variablesFromJob(job)
	if err != nil || len(variables) == 0 {
		return env, err
	}
	for name, value := range variables {
		key := "TF_VAR_" + name + "="
		filtered := env[:0]
		for _, entry := range env {
			if len(entry) >= len(key) && entry[:len(key)] == key {
				continue
			}
			filtered = append(filtered, entry)
		}
		env = filtered
		if !job.VariablesAsArguments {
			env = append(env, key+value)
		}
	}
	return env, nil
}

// jobVariableArguments passes the run's variables as Terraform -var arguments,
// in name order, for a Terraform CLI run whose values are HCL literals. They
// outrank the configuration's variable files, as a local -var does.
func jobVariableArguments(job store.Job) ([]string, error) {
	if !job.VariablesAsArguments {
		return nil, nil
	}
	variables, err := variablesFromJob(job)
	if err != nil || len(variables) == 0 {
		return nil, err
	}
	names := make([]string, 0, len(variables))
	for name := range variables {
		names = append(names, name)
	}
	sort.Strings(names)
	args := make([]string, 0, 2*len(names))
	for _, name := range names {
		args = append(args, "-var", name+"="+variables[name])
	}
	return args, nil
}
