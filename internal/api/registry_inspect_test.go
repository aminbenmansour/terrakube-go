package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/registry"
)

func TestModuleRegistryDetails(t *testing.T) {
	repository := t.TempDir()
	files := map[string]string{
		"main.tf":                "resource \"null_resource\" \"example\" {}\n",
		"variables.tf":           "variable \"name\" {\n  type = string\n  description = \"Name\"\n  default = \"acme\"\n}\n",
		"outputs.tf":             "output \"id\" {\n  description = \"The id\"\n  value = null_resource.example.id\n}\n",
		"README.md":              "# module\n",
		"modules/subnet/main.tf": "variable \"az\" { type = string }\n",
	}
	for name, content := range files {
		path := filepath.Join(repository, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create directory for %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	runGit(t, repository, "init", "--quiet")
	runGit(t, repository, "add", ".")
	runGit(t, repository, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--quiet", "-m", "init")
	runGit(t, repository, "tag", "v1.0.0")

	q := newRegistryStub()
	q.modules[0].Source = repository
	q.moduleVersions[0].GitTag = strPtr("v1.0.0")
	handler := registryProtocolHandler(q, "")
	base := "/simple-governance/capture/aws/1.0.0/details"

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-cache, private" {
		t.Errorf("Cache-Control = %q", got)
	}
	if got := rec.Header().Get("Vary"); got != "Authorization" {
		t.Errorf("Vary = %q", got)
	}
	var details registry.ModuleDetails
	if err := json.Unmarshal(rec.Body.Bytes(), &details); err != nil {
		t.Fatalf("decode: %v; body = %s", err, rec.Body.String())
	}
	if len(details.Submodules) != 1 || details.Submodules[0] != "subnet" {
		t.Errorf("submodules = %v", details.Submodules)
	}
	if len(details.Variables) != 1 || details.Variables[0].Name != "name" ||
		details.Variables[0].Type == nil || *details.Variables[0].Type != "string" ||
		details.Variables[0].DefaultValue == nil || *details.Variables[0].DefaultValue != `"acme"` {
		t.Errorf("variables = %+v", details.Variables)
	}
	if len(details.Outputs) != 1 || details.Outputs[0].Name != "id" {
		t.Errorf("outputs = %+v", details.Outputs)
	}
	if len(details.Resources) != 1 || details.Resources[0] != (registry.ModuleResource{Type: "null_resource", Name: "example"}) {
		t.Errorf("resources = %+v", details.Resources)
	}
	if details.Readme == nil || *details.Readme != "# module\n" {
		t.Errorf("readme = %v", details.Readme)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+"?submodule=subnet", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("submodule status = %d: %s", rec.Code, rec.Body.String())
	}
	details = registry.ModuleDetails{}
	if err := json.Unmarshal(rec.Body.Bytes(), &details); err != nil {
		t.Fatalf("decode submodule: %v", err)
	}
	if len(details.Variables) != 1 || details.Variables[0].Name != "az" || details.Readme != nil {
		t.Errorf("submodule details = %+v", details)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, base+"?submodule=missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown submodule status = %d, want 404", rec.Code)
	}
}
