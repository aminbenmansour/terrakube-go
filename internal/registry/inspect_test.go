package registry

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"
)

func moduleZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", name, err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatalf("write zip entry %s: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buffer.Bytes()
}

var inspectorModule = map[string]string{
	"main.tf":                        "resource \"aws_vpc\" \"main\" { cidr_block = var.cidr }\n",
	"variables.tf":                   "variable \"cidr\" {\n  type = string\n  description = \"VPC CIDR\"\n  default = \"10.0.0.0/16\"\n}\n",
	"outputs.tf":                     "output \"vpc_id\" {\n  description = \"The VPC id\"\n  value = aws_vpc.main.id\n}\n",
	"README.md":                      "# root",
	"terraform.tfvars":               "cidr = \"1.2.3.4/32\"\n",
	"examples/basic/main.tf":         "variable \"not_a_root_variable\" {}\n",
	"modules/subnet/main.tf":         "variable \"az\" { type = string }\nresource \"aws_subnet\" \"this\" {}\n",
	"modules/subnet/README.md":       "# subnet",
	"modules/subnet/nested/extra.tf": "output \"nested\" { value = 1 }\n",
	"modules/nat/main.tf":            "variable \"count_nat\" { default = 1 }\n",
}

func TestInspectRootModuleListsOnlyItsOwnFiles(t *testing.T) {
	details, err := InspectModule(moduleZip(t, inspectorModule), "")
	if err != nil {
		t.Fatalf("InspectModule: %v", err)
	}
	if got := strings.Join(details.Submodules, ","); got != "nat,subnet" {
		t.Errorf("submodules = %q", got)
	}
	if len(details.Variables) != 1 {
		t.Fatalf("variables = %+v", details.Variables)
	}
	variable := details.Variables[0]
	if variable.Name != "cidr" || value(variable.Type) != "string" ||
		value(variable.Description) != "VPC CIDR" || value(variable.DefaultValue) != `"10.0.0.0/16"` {
		t.Errorf("variable = %s type=%q description=%q default=%q",
			variable.Name, value(variable.Type), value(variable.Description), value(variable.DefaultValue))
	}
	if len(details.Outputs) != 1 || details.Outputs[0].Name != "vpc_id" || value(details.Outputs[0].Description) != "The VPC id" {
		t.Errorf("outputs = %+v", details.Outputs)
	}
	if len(details.Resources) != 1 || details.Resources[0] != (ModuleResource{Type: "aws_vpc", Name: "main"}) {
		t.Errorf("resources = %+v", details.Resources)
	}
	if value(details.Readme) != "# root" {
		t.Errorf("readme = %v", value(details.Readme))
	}
}

func TestInspectSubmoduleIncludesNestedFiles(t *testing.T) {
	details, err := InspectModule(moduleZip(t, inspectorModule), "subnet")
	if err != nil {
		t.Fatalf("InspectModule: %v", err)
	}
	if len(details.Variables) != 1 || details.Variables[0].Name != "az" {
		t.Errorf("variables = %+v", details.Variables)
	}
	if len(details.Outputs) != 1 || details.Outputs[0].Name != "nested" {
		t.Errorf("outputs = %+v", details.Outputs)
	}
	if len(details.Resources) != 1 || details.Resources[0] != (ModuleResource{Type: "aws_subnet", Name: "this"}) {
		t.Errorf("resources = %+v", details.Resources)
	}
	if value(details.Readme) != "# subnet" {
		t.Errorf("readme = %v", value(details.Readme))
	}
}

func TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(t *testing.T) {
	archive := moduleZip(t, map[string]string{
		"Readme.md":                "# root",
		"modules/a/readme.md":      "# a",
		"modules/a/docs/README.md": "# not the submodule readme",
		"modules/b/main.tf":        "",
	})
	root, _ := InspectModule(archive, "")
	if value(root.Readme) != "# root" {
		t.Errorf("root readme = %v", value(root.Readme))
	}
	a, _ := InspectModule(archive, "a")
	if value(a.Readme) != "# a" {
		t.Errorf("submodule readme = %v", value(a.Readme))
	}
	b, _ := InspectModule(archive, "b")
	if b.Readme != nil {
		t.Errorf("missing readme = %v", value(b.Readme))
	}
}

func TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge(t *testing.T) {
	oversized := moduleZip(t, map[string]string{
		"main.tf":               strings.Repeat(" ", maxInspectedFileBytes+1),
		"modules/other/main.tf": "",
	})
	if _, err := InspectModule(oversized, ""); !errors.Is(err, ErrArchiveTooLarge) {
		t.Errorf("oversized file error = %v", err)
	}
	many := map[string]string{}
	for i := 0; i < 9; i++ {
		many[string(rune('a'+i))+".tf"] = strings.Repeat(" ", maxInspectedFileBytes)
	}
	if _, err := InspectModule(moduleZip(t, many), ""); !errors.Is(err, ErrArchiveTooLarge) {
		t.Errorf("many files error = %v", err)
	}
	if details, err := InspectModule(oversized, "other"); err != nil || len(details.Variables) != 0 {
		t.Errorf("files outside the module should not be read: %+v, %v", details, err)
	}
}

func TestInspectUnknownSubmoduleIsNotFound(t *testing.T) {
	archive := moduleZip(t, map[string]string{
		"modules/./main.tf":  "",
		"modules/../main.tf": "",
		"modules/ok/main.tf": "",
	})
	root, err := InspectModule(archive, "")
	if err != nil {
		t.Fatalf("InspectModule: %v", err)
	}
	if got := strings.Join(root.Submodules, ","); got != "ok" {
		t.Errorf("submodules = %q", got)
	}
	for _, submodule := range []string{"missing", "..", "ok/../ok", "ok/"} {
		if _, err := InspectModule(archive, submodule); !errors.Is(err, ErrSubmoduleNotFound) {
			t.Errorf("%q error = %v", submodule, err)
		}
	}
}

func value[T any](pointer *T) T {
	if pointer == nil {
		var zero T
		return zero
	}
	return *pointer
}
