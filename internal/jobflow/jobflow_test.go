package jobflow

import (
	"encoding/base64"
	"reflect"
	"testing"
)

func encode(yaml string) *string {
	encoded := base64.StdEncoding.EncodeToString([]byte(yaml))
	return &encoded
}

func TestParseReadsTheFlow(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: terraformPlan\n" +
		"    step: 100\n" +
		"    name: Terraform Plan\n" +
		"  - type: terraformApply\n" +
		"    step: 200\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	want := []Step{
		{Number: 100, Type: "terraformPlan", Name: "Terraform Plan"},
		{Number: 200, Type: "terraformApply", Name: "Running Step200"},
	}
	if !reflect.DeepEqual(steps, want) {
		t.Errorf("steps = %+v, want %+v", steps, want)
	}
}

func TestParseReadsCommands(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: customScripts\n" +
		"    step: 100\n" +
		"    commands:\n" +
		"      - runtime: bash\n" +
		"        priority: 200\n" +
		"        verbose: true\n" +
		"        script: |\n" +
		"          echo second\n" +
		"      - runtime: GROOVY\n" +
		"        priority: 100\n" +
		"        script: echo first\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	want := []Command{
		{Runtime: "BASH", Priority: 200, Verbose: true, Script: "echo second\n"},
		{Runtime: "GROOVY", Priority: 100, Script: "echo first"},
	}
	if len(steps) != 1 || !reflect.DeepEqual(steps[0].Commands, want) {
		t.Errorf("commands = %+v, want %+v", steps[0].Commands, want)
	}
}

func TestParseReadsStepHooks(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: terraformPlan\n" +
		"    step: 100\n" +
		"    commands:\n" +
		"      - runtime: BASH\n" +
		"        priority: 100\n" +
		"        beforeInit: true\n" +
		"        script: echo init\n" +
		"      - runtime: BASH\n" +
		"        priority: 200\n" +
		"        before: true\n" +
		"        script: echo before\n" +
		"      - runtime: BASH\n" +
		"        priority: 300\n" +
		"        after: true\n" +
		"        script: echo after\n" +
		"    onFailure:\n" +
		"      - runtime: BASH\n" +
		"        priority: 100\n" +
		"        script: echo failed\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	wantCommands := []Command{
		{Runtime: "BASH", Priority: 100, BeforeInit: true, Script: "echo init"},
		{Runtime: "BASH", Priority: 200, Before: true, Script: "echo before"},
		{Runtime: "BASH", Priority: 300, After: true, Script: "echo after"},
	}
	wantOnFailure := []Command{{Runtime: "BASH", Priority: 100, Script: "echo failed"}}
	if len(steps) != 1 || !reflect.DeepEqual(steps[0].Commands, wantCommands) {
		t.Errorf("commands = %+v, want %+v", steps[0].Commands, wantCommands)
	}
	if !reflect.DeepEqual(steps[0].OnFailure, wantOnFailure) {
		t.Errorf("onFailure = %+v, want %+v", steps[0].OnFailure, wantOnFailure)
	}
}

func TestParseReadsOnReject(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: approval\n" +
		"    step: 150\n" +
		"    onReject:\n" +
		"      - runtime: bash\n" +
		"        priority: 20\n" +
		"        verbose: true\n" +
		"        script: echo rejected\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	want := []Command{{Runtime: "BASH", Priority: 20, Verbose: true, Script: "echo rejected"}}
	if len(steps) != 1 || !reflect.DeepEqual(steps[0].OnReject, want) {
		t.Errorf("onReject = %+v, want %+v", steps[0].OnReject, want)
	}
}

func TestParseReadsArtifacts(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: terraformPlan\n" +
		"    step: 100\n" +
		"    artifacts:\n" +
		"      - build/**\n" +
		"      - ${LAMBDA_DIR}/*.zip\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	want := []string{"build/**", "${LAMBDA_DIR}/*.zip"}
	if len(steps) != 1 || !reflect.DeepEqual(steps[0].Artifacts, want) {
		t.Errorf("artifacts = %+v, want %+v", steps[0].Artifacts, want)
	}
}

func TestParseReadsImportCommands(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: terraformPlan\n" +
		"    step: 100\n" +
		"    importCommands:\n" +
		"      repository: https://github.com/example/commands\n" +
		"      folder: shared/\n" +
		"      branch: main\n" +
		"      vcsId: 6f1c4f0e-9e0a-4f0e-8f6b-2b6f4a0e3c11\n" +
		"      inputsEnv:\n" +
		"        AWS_REGION: region\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	want := &ImportCommands{
		Repository: "https://github.com/example/commands",
		Folder:     "shared/",
		Branch:     "main",
		VcsID:      "6f1c4f0e-9e0a-4f0e-8f6b-2b6f4a0e3c11",
		InputsEnv:  map[string]string{"AWS_REGION": "region"},
	}
	if len(steps) != 1 || !reflect.DeepEqual(steps[0].ImportCommands, want) {
		t.Errorf("importCommands = %+v, want %+v", steps[0].ImportCommands, want)
	}
}

func TestParseCommands(t *testing.T) {
	commands, err := ParseCommands([]byte("commands:\n" +
		"  - runtime: bash\n" +
		"    script: echo imported\n" +
		"    priority: 30\n" +
		"    before: true\n" +
		"    verbose: true\n"))
	if err != nil {
		t.Fatalf("ParseCommands() = %v", err)
	}
	want := []Command{{Runtime: "BASH", Script: "echo imported", Priority: 30, Before: true, Verbose: true}}
	if !reflect.DeepEqual(commands, want) {
		t.Errorf("commands = %+v, want %+v", commands, want)
	}
	if _, err := ParseCommands([]byte("commands: [")); err == nil {
		t.Error("ParseCommands() = nil for invalid YAML, want an error")
	}
}

func TestParseReadsApprovalTeam(t *testing.T) {
	tcl := encode("flow:\n  - type: approval\n    step: 150\n    team: platform\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	if len(steps) != 1 || steps[0].Team != "platform" {
		t.Errorf("steps = %+v, want the approval team", steps)
	}
}

func TestParseReadsIgnoreError(t *testing.T) {
	tcl := encode("flow:\n  - type: terraformPlan\n    step: 100\n    ignoreError: true\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	if len(steps) != 1 || !steps[0].IgnoreError {
		t.Errorf("steps = %+v, want ignoreError on the plan", steps)
	}
}

func TestParseReadsRequireSavedPlan(t *testing.T) {
	tcl := encode("flow:\n  - type: terraformApply\n    step: 200\n    requireSavedPlan: true\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	if len(steps) != 1 || !steps[0].RequireSavedPlan {
		t.Errorf("steps = %+v, want requireSavedPlan on the apply", steps)
	}
}

func TestParseReadsStepInputs(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: terraformPlan\n" +
		"    step: 100\n" +
		"    inputsEnv:\n" +
		"      MY_ENV: $SHARED_ENV\n" +
		"    inputsTerraform:\n" +
		"      my_var: $SHARED_TF\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	wantEnv := map[string]string{"MY_ENV": "$SHARED_ENV"}
	wantTerraform := map[string]string{"my_var": "$SHARED_TF"}
	if len(steps) != 1 || !reflect.DeepEqual(steps[0].InputsEnv, wantEnv) ||
		!reflect.DeepEqual(steps[0].InputsTerraform, wantTerraform) {
		t.Errorf("inputs = %+v / %+v, want %+v / %+v",
			steps[0].InputsEnv, steps[0].InputsTerraform, wantEnv, wantTerraform)
	}
}

func TestParseReadsScheduleTemplates(t *testing.T) {
	tcl := encode("flow:\n" +
		"  - type: scheduleTemplates\n" +
		"    step: 100\n" +
		"    templates:\n" +
		"      - name: nightly\n" +
		"        schedule: '0 0 0 * * ?'\n" +
		"      - name: weekly\n" +
		"        schedule: '0 0 0 ? * 1'\n")
	steps, err := Parse(tcl)
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	want := []ScheduleTemplate{
		{Name: "nightly", Schedule: "0 0 0 * * ?"},
		{Name: "weekly", Schedule: "0 0 0 ? * 1"},
	}
	if len(steps) != 1 || !reflect.DeepEqual(steps[0].Templates, want) {
		t.Errorf("templates = %+v, want %+v", steps, want)
	}
}

func TestParseRejectsUnreadableTemplates(t *testing.T) {
	plain := "flow:\n  - type: terraformPlan\n    step: 100\n"
	cases := []struct {
		name string
		tcl  *string
	}{
		{"not base64", &plain},
		{"not yaml", encode("\x00\x01")},
		{"no flow", encode("version: 1\n")},
		{"no step", encode("flow:\n  - type: terraformPlan\n")},
		{"duplicate step", encode("flow:\n  - type: terraformPlan\n    step: 100\n  - type: approval\n    step: 100\n")},
	}
	for _, tc := range cases {
		if _, err := Parse(tc.tcl); err == nil {
			t.Errorf("%s: Parse() accepted the template", tc.name)
		}
	}
}

func TestSeed(t *testing.T) {
	if steps := Seed(nil); !reflect.DeepEqual(steps, DefaultSteps()) {
		t.Errorf("Seed(nil) = %+v, want the default flow", steps)
	}
	broken := "not base64"
	steps := Seed(&broken)
	if len(steps) != 1 || steps[0].Type != TypeYamlError || steps[0].Number != 100 {
		t.Errorf("Seed(broken) = %+v, want a yamlError step", steps)
	}
	if steps[0].Error == "" {
		t.Error("the yamlError step carries no message")
	}
}

func TestIsPlanOnly(t *testing.T) {
	tests := []struct {
		name string
		tcl  *string
		want bool
	}{
		{name: "no flow", tcl: nil},
		{name: "plan only", tcl: encode("flow:\n  - type: terraformPlan\n    step: 100\n"), want: true},
		{
			name: "plan and plan destroy",
			tcl:  encode("flow:\n  - type: terraformPlan\n    step: 100\n  - type: terraformPlanDestroy\n    step: 200\n"),
			want: true,
		},
		{name: "apply", tcl: encode("flow:\n  - type: terraformPlan\n    step: 100\n  - type: terraformApply\n    step: 200\n")},
		{name: "unreadable flow", tcl: encode("not base64")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsPlanOnly(test.tcl); got != test.want {
				t.Errorf("IsPlanOnly() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestTemplateDestroys(t *testing.T) {
	tests := []struct {
		name string
		tcl  *string
		want Destruction
	}{
		{name: "no flow", tcl: nil, want: DestructionNo},
		{name: "blank flow", tcl: encode(""), want: DestructionNo},
		{name: "plan only", tcl: encode("flow:\n  - type: terraformPlan\n    step: 100\n"), want: DestructionNo},
		{
			name: "destroy without approval",
			tcl:  encode("flow:\n  - type: terraformPlanDestroy\n    step: 100\n  - type: terraformDestroy\n    step: 200\n"),
			want: DestructionWithoutApproval,
		},
		{
			name: "apply after a destroy plan without approval",
			tcl:  encode("flow:\n  - type: terraformPlanDestroy\n    step: 100\n  - type: terraformApply\n    step: 200\n"),
			want: DestructionWithoutApproval,
		},
		{
			name: "destroy after approval",
			tcl: encode("flow:\n  - type: terraformPlanDestroy\n    step: 100\n" +
				"  - type: approval\n    step: 150\n  - type: terraformDestroy\n    step: 200\n"),
			want: DestructionAfterApproval,
		},
		{name: "unreadable flow", tcl: encode("not base64"), want: DestructionWithoutApproval},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := TemplateDestroys(test.tcl); got != test.want {
				t.Errorf("TemplateDestroys() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestAppliesWithoutApproval(t *testing.T) {
	tests := []struct {
		name string
		tcl  *string
		want bool
	}{
		{name: "no flow", tcl: nil},
		{name: "plan only", tcl: encode("flow:\n  - type: terraformPlan\n    step: 100\n")},
		{
			name: "apply with no approval",
			tcl:  encode("flow:\n  - type: terraformPlan\n    step: 100\n  - type: terraformApply\n    step: 200\n"),
			want: true,
		},
		{
			name: "apply after an approval",
			tcl: encode("flow:\n  - type: terraformPlan\n    step: 100\n" +
				"  - type: approval\n    step: 150\n  - type: terraformApply\n    step: 200\n"),
		},
		{
			name: "destroy apply does not count as an apply",
			tcl: encode("flow:\n  - type: terraformPlanDestroy\n    step: 100\n" +
				"  - type: terraformApply\n    step: 200\n"),
		},
		{name: "unreadable flow", tcl: encode("not base64"), want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := AppliesWithoutApproval(test.tcl); got != test.want {
				t.Errorf("AppliesWithoutApproval() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestTypeForStep(t *testing.T) {
	tcl := encode("flow:\n  - type: terraformPlanDestroy\n    step: 100\n")
	step, found, err := TypeForStep(tcl, 100)
	if err != nil || !found || step.Type != TypeTerraformPlanDestroy {
		t.Errorf("TypeForStep() = %+v, %v, %v", step, found, err)
	}
	if _, found, err := TypeForStep(tcl, 150); err != nil || found {
		t.Errorf("TypeForStep(150) = found %v, %v; want absent", found, err)
	}
	if _, found, err := TypeForStep(nil, 100); err != nil || found {
		t.Errorf("TypeForStep(no TCL) = found %v, %v; want absent", found, err)
	}
}
