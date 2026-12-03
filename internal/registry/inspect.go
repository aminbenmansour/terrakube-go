package registry

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Errors the module details endpoint maps to 404 and 422.
var (
	ErrSubmoduleNotFound = errors.New("submodule not found")
	ErrArchiveTooLarge   = errors.New("module archive is too large to inspect")
)

const (
	maxInspectedFileBytes  = 4 * 1024 * 1024
	maxInspectedTotalBytes = 32 * 1024 * 1024
)

// ModuleDetails is what the UI shows on a module's detail page: the inputs,
// outputs and resources declared by the module's own .tf files, its submodule
// names and its README.
type ModuleDetails struct {
	Submodules []string         `json:"submodules"`
	Variables  []ModuleVariable `json:"variables"`
	Outputs    []ModuleOutput   `json:"outputs"`
	Resources  []ModuleResource `json:"resources"`
	Readme     *string          `json:"readme"`
}

// ModuleVariable keeps type and default as the raw HCL expressions, exactly as
// written, as upstream's ModuleDetailsDTO does.
type ModuleVariable struct {
	Name         string  `json:"name"`
	Type         *string `json:"type"`
	Description  *string `json:"description"`
	DefaultValue *string `json:"defaultValue"`
}

type ModuleOutput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type ModuleResource struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

// InspectModule reads a module version's zip and extracts its detail page. An
// empty submodule inspects the root module (its top-level .tf files); any other
// value inspects everything under modules/<submodule>/.
func InspectModule(archive []byte, submodule string) (ModuleDetails, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return ModuleDetails{}, fmt.Errorf("read module archive: %w", err)
	}

	prefix := ""
	if submodule != "" {
		prefix = "modules/" + submodule + "/"
	}
	submodules := map[string]struct{}{}
	var hcl strings.Builder
	var readme *string
	totalBytes := 0

	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		name := entry.Name
		if strings.HasPrefix(name, "modules/") {
			parts := strings.Split(name, "/")
			if len(parts) > 2 && parts[1] != "" && parts[1] != "." && parts[1] != ".." {
				submodules[parts[1]] = struct{}{}
			}
		}
		if !strings.HasPrefix(name, prefix) || (prefix == "" && strings.Contains(name, "/")) {
			continue
		}
		file := name[len(prefix):]
		isTerraform := strings.HasSuffix(file, ".tf")
		isReadme := strings.EqualFold(file, "README.md")
		if !isTerraform && !isReadme {
			continue
		}

		content, err := readZipEntry(entry)
		if err != nil {
			return ModuleDetails{}, err
		}
		totalBytes += len(content)
		if len(content) > maxInspectedFileBytes || totalBytes > maxInspectedTotalBytes {
			return ModuleDetails{}, fmt.Errorf("%w: %s", ErrArchiveTooLarge, name)
		}
		text := string(content)
		if isTerraform {
			hcl.WriteByte('\n')
			hcl.WriteString(text)
		} else {
			readme = &text
		}
	}

	if prefix != "" {
		if _, ok := submodules[submodule]; !ok {
			return ModuleDetails{}, fmt.Errorf("%w: %s", ErrSubmoduleNotFound, submodule)
		}
	}

	blocks, err := topLevelBlocks(hcl.String())
	if err != nil {
		return ModuleDetails{}, err
	}
	details := ModuleDetails{
		Submodules: submoduleNames(submodules),
		Variables:  []ModuleVariable{},
		Outputs:    []ModuleOutput{},
		Resources:  []ModuleResource{},
		Readme:     readme,
	}
	variableIndex := map[string]int{}
	outputIndex := map[string]int{}
	for _, block := range blocks {
		switch block.typ {
		case "variable":
			name := block.label(0)
			attributes, err := blockAttributes(block.body)
			if err != nil {
				return ModuleDetails{}, err
			}
			value := ModuleVariable{
				Name:         name,
				Type:         rawAttribute(attributes, "type"),
				Description:  unquoteAttribute(attributes, "description"),
				DefaultValue: rawAttribute(attributes, "default"),
			}
			if index, ok := variableIndex[name]; ok {
				details.Variables[index] = value
			} else {
				variableIndex[name] = len(details.Variables)
				details.Variables = append(details.Variables, value)
			}
		case "output":
			name := block.label(0)
			attributes, err := blockAttributes(block.body)
			if err != nil {
				return ModuleDetails{}, err
			}
			value := ModuleOutput{Name: name, Description: unquoteAttribute(attributes, "description")}
			if index, ok := outputIndex[name]; ok {
				details.Outputs[index] = value
			} else {
				outputIndex[name] = len(details.Outputs)
				details.Outputs = append(details.Outputs, value)
			}
		case "resource":
			details.Resources = append(details.Resources, ModuleResource{Type: block.label(0), Name: block.label(1)})
		}
	}
	return details, nil
}

func readZipEntry(entry *zip.File) ([]byte, error) {
	reader, err := entry.Open()
	if err != nil {
		return nil, fmt.Errorf("open module archive entry %s: %w", entry.Name, err)
	}
	defer reader.Close()
	content, err := io.ReadAll(io.LimitReader(reader, maxInspectedFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read module archive entry %s: %w", entry.Name, err)
	}
	return content, nil
}

func rawAttribute(attributes map[string]string, name string) *string {
	raw, ok := attributes[name]
	if !ok {
		return nil
	}
	return &raw
}

func unquoteAttribute(attributes map[string]string, name string) *string {
	raw := rawAttribute(attributes, name)
	if raw == nil {
		return nil
	}
	value := unquote(*raw)
	return &value
}

func submoduleNames(set map[string]struct{}) []string {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
