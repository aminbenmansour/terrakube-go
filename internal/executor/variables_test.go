package executor

import (
	"reflect"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func jobWithVariables(value string, asArguments bool) store.Job {
	return store.Job{EncryptedVariables: &value, VariablesAsArguments: asArguments}
}

func TestApplyJobVariablesReplacesTheWorkspaceValue(t *testing.T) {
	job := jobWithVariables(`{"region":"eu"}`, false)
	env, err := applyJobVariables(job, []string{"TF_VAR_region=workspace", "TF_VAR_keep=1"})
	if err != nil {
		t.Fatalf("applyJobVariables() = %v", err)
	}
	want := []string{"TF_VAR_keep=1", "TF_VAR_region=eu"}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
}

func TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(t *testing.T) {
	job := jobWithVariables(`{"region":"\"eu\""}`, true)
	env, err := applyJobVariables(job, []string{"TF_VAR_region=workspace", "TF_VAR_keep=1"})
	if err != nil {
		t.Fatalf("applyJobVariables() = %v", err)
	}
	want := []string{"TF_VAR_keep=1"}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
	args, err := jobVariableArguments(job)
	if err != nil {
		t.Fatalf("jobVariableArguments() = %v", err)
	}
	if want := []string{"-var", `region="eu"`}; !reflect.DeepEqual(args, want) {
		t.Errorf("args = %v, want %v", args, want)
	}
}

func TestJobVariablesIgnorePlainJobsAndBrokenValues(t *testing.T) {
	args, err := jobVariableArguments(store.Job{})
	if err != nil || args != nil {
		t.Errorf("plain job = %v, %v; want no arguments", args, err)
	}
	if _, err := applyJobVariables(jobWithVariables("not json", false), nil); err == nil {
		t.Error("broken variables were accepted")
	}
}
