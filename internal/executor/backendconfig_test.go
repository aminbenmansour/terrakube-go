package executor

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestStripBackendConfigArguments(t *testing.T) {
	cases := []struct {
		name       string
		arguments  string
		want       string
		wantRemove []string
	}{
		{"no arguments", "-upgrade '-plugin-dir=/opt/my plugins'", "-upgrade '-plugin-dir=/opt/my plugins'", nil},
		{"blank", "  ", "  ", nil},
		{"equals form names the key", "-backend-config=role_arn=arn:aws:iam::1:role/secret", "", []string{"role_arn"}},
		{"separate value form", "-backend-config cfg.hcl -upgrade", "-upgrade", []string{"cfg.hcl"}},
		{"double dash", "--backend-config=cfg.hcl --backend-config bucket=b", "", []string{"cfg.hcl", "bucket"}},
		{"keeps the other words", "-upgrade -backend-config=cfg.hcl '-plugin-dir=/opt/my plugins' -backend-config=\"key=a b\" -reconfigure", "-upgrade '-plugin-dir=/opt/my plugins' -reconfigure", []string{"cfg.hcl", "key"}},
		{"quoted flag name", "'-backend-config=cfg.hcl' -upgrade", "-upgrade", []string{"cfg.hcl"}},
		{"another flag", "-backend=false -backend-config-file=x", "-backend=false -backend-config-file=x", nil},
		{"trailing flag without a value", "-upgrade -backend-config", "-upgrade", []string{"(no value)"}},
		{"unbalanced quote", "-backend-config='key=a", "-backend-config='key=a", nil},
	}
	for _, tc := range cases {
		got, removed := stripBackendConfigArguments(tc.arguments)
		if got != tc.want {
			t.Errorf("%s: arguments = %q, want %q", tc.name, got, tc.want)
		}
		if strings.Join(removed, ",") != strings.Join(tc.wantRemove, ",") {
			t.Errorf("%s: removed = %v, want %v", tc.name, removed, tc.wantRemove)
		}
	}
}

func TestEnvironmentStripsBackendConfigFromInitArguments(t *testing.T) {
	st := &variableStore{vars: []store.Variable{
		{VariableKey: "TF_CLI_ARGS_init", VariableValue: "-upgrade -backend-config bucket=secret-bucket -backend-config=role_arn=arn:secret-role", VariableCategory: "ENV"},
		{VariableKey: "TF_CLI_ARGS_plan", VariableValue: "-backend-config=kept-on-plan", VariableCategory: "ENV"},
	}}
	var logs bytes.Buffer
	e := New(Deps{
		Store:  st,
		Logger: slog.New(slog.NewTextHandler(&logs, nil)),
	})

	env, _, err := e.environment(context.Background(),
		store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		store.Workspace{ID: "ws-1"},
		store.Step{ID: "step-1"},
		jobflow.Step{})
	if err != nil {
		t.Fatalf("environment: %v", err)
	}

	if got := envValue(env, "TF_CLI_ARGS_init"); got != "-upgrade" {
		t.Errorf("TF_CLI_ARGS_init = %q, want -upgrade", got)
	}
	if got := envValue(env, "TF_CLI_ARGS_plan"); got != "-backend-config=kept-on-plan" {
		t.Errorf("TF_CLI_ARGS_plan = %q, want it untouched", got)
	}
	if strings.Contains(logs.String(), "secret-bucket") || strings.Contains(logs.String(), "secret-role") {
		t.Errorf("log names a backend config value: %s", logs.String())
	}
	for _, key := range []string{"bucket", "role_arn"} {
		if !strings.Contains(logs.String(), key) {
			t.Errorf("log does not name %q: %s", key, logs.String())
		}
	}
}
