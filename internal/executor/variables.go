package executor

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/hclliteral"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const runVariablesFileName = "terrakube-run-variables.tfvars"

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

// jobRunVariables reads the CLI run's HCL literals. String literals are
// decoded for -var arguments; every other literal is returned as written for
// the variable file, so Terraform keeps its type.
func jobRunVariables(job store.Job) (map[string]string, map[string]string, error) {
	if !job.VariablesAsArguments {
		return nil, nil, nil
	}
	variables, err := variablesFromJob(job)
	if err != nil || len(variables) == 0 {
		return nil, nil, err
	}
	stringsOnly := make(map[string]string, len(variables))
	structured := make(map[string]string, len(variables))
	for name, literal := range variables {
		parsed, err := hclliteral.Parse(literal)
		if err != nil {
			// The message names no variable value.
			return nil, nil, errors.New("could not read the stored job variables")
		}
		if parsed.IsString {
			stringsOnly[name] = parsed.Decoded
		} else {
			structured[name] = literal
		}
	}
	return stringsOnly, structured, nil
}

// jobVariableArguments passes the run's string variables as Terraform -var
// arguments, in name order, for a Terraform CLI run whose values are HCL
// literals. Structured values travel in the variable file instead, and
// arguments outrank the configuration's variable files as a local -var does.
func jobVariableArguments(job store.Job) ([]string, error) {
	if !job.VariablesAsArguments {
		return nil, nil
	}
	variables, _, err := jobRunVariables(job)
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

// writeRunVariablesFile writes structured HCL literals where Terraform reads
// them with -var-file, readable by its owner only.
func writeRunVariablesFile(dir string, variables map[string]string) (string, error) {
	names := make([]string, 0, len(variables))
	for name := range variables {
		names = append(names, name)
	}
	sort.Strings(names)
	var content strings.Builder
	for _, name := range names {
		literal := variables[name]
		if !hclliteral.ValidName(name) || strings.TrimSpace(literal) == "" {
			return "", errors.New("invalid run variable")
		}
		content.WriteString(name)
		content.WriteString(" = ")
		content.WriteString(literal)
		content.WriteByte('\n')
	}
	path := filepath.Join(dir, runVariablesFileName)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content.String()), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// addRunVariablesArgument appends -var-file as one shell-quoted word, as
// Terraform splits TF_CLI_ARGS_ plan/destroy/apply like a shell.
func addRunVariablesArgument(existing, file string) string {
	argument := "'-var-file=" + strings.ReplaceAll(file, "'", "'\\''") + "'"
	if strings.TrimSpace(existing) == "" {
		return argument
	}
	return existing + " " + argument
}

// withRunVariablesFile adds the variable file to Terraform's command-line
// arguments for the named commands, preserving arguments a workspace variable
// already set.
func withRunVariablesFile(env []string, file string, commands ...string) []string {
	if file == "" || len(commands) == 0 {
		return env
	}
	result := append([]string{}, env...)
	for _, command := range commands {
		key := "TF_CLI_ARGS_" + command
		value := addRunVariablesArgument(lastEnvironmentValue(env, key), file)
		filtered := result[:0]
		prefix := key + "="
		for _, entry := range result {
			if !strings.HasPrefix(entry, prefix) {
				filtered = append(filtered, entry)
			}
		}
		result = append(filtered, key+"="+value)
	}
	return result
}

func lastEnvironmentValue(env []string, key string) string {
	prefix := key + "="
	value := ""
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			value = strings.TrimPrefix(entry, prefix)
		}
	}
	return value
}
