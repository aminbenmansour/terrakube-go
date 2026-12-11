// Package jobflow reads the flow a job's TCL template carries. Upstream's
// TclService parses the same base64 YAML into steps and, at execution, looks
// the current step up by number to learn its type.
package jobflow

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"go.yaml.in/yaml/v3"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// Step is one flow entry: the step number the executor keys on, its type and
// the name the run page shows. A scheduleTemplates step carries the templates
// to schedule.
type Step struct {
	Number    int32
	Type      string
	Name      string
	Error     string
	Commands  []Command
	OnFailure []Command
	// OnReject runs instead of Commands when the run is rejected.
	OnReject  []Command
	Templates []ScheduleTemplate
	// Artifacts are the globs of files a plan step hands to its apply step.
	Artifacts []string
	// ImportCommands names a repository whose commands.yaml supplies this
	// step's Commands, as upstream's flow.importCommands does.
	ImportCommands *ImportCommands
	// IgnoreError keeps the run going when the terraform command fails, as
	// upstream's flow.ignoreError does.
	IgnoreError bool
	// RequireSavedPlan makes an apply fail when the plan step's artifact is
	// missing, as upstream's flow.requireSavedPlan does.
	RequireSavedPlan bool
	// InputsEnv and InputsTerraform name the organization globals a step runs
	// with, instead of every global of their category.
	InputsEnv       map[string]string
	InputsTerraform map[string]string
	// Team is the approval step's team: only its members may approve the run.
	Team string
}

// ImportCommands is a step's imported command repository: the clone source, the
// branch and folder holding commands.yaml, the VCS connection private clones
// authenticate with, and the organization globals the step runs with.
type ImportCommands struct {
	Repository      string
	Folder          string
	Branch          string
	VcsID           string
	InputsEnv       map[string]string
	InputsTerraform map[string]string
}

type importCommandsYAML struct {
	Repository      string            `yaml:"repository"`
	Folder          string            `yaml:"folder"`
	Branch          string            `yaml:"branch"`
	VcsID           string            `yaml:"vcsId"`
	InputsEnv       map[string]string `yaml:"inputsEnv"`
	InputsTerraform map[string]string `yaml:"inputsTerraform"`
}

// commandYAML is one command as a flow step or a commands.yaml writes it.
type commandYAML struct {
	Runtime    string `yaml:"runtime"`
	Script     string `yaml:"script"`
	Priority   int    `yaml:"priority"`
	Verbose    bool   `yaml:"verbose"`
	Before     bool   `yaml:"before"`
	After      bool   `yaml:"after"`
	BeforeInit bool   `yaml:"beforeInit"`
}

func (c commandYAML) toCommand() Command {
	return Command{
		Runtime:    strings.ToUpper(strings.TrimSpace(c.Runtime)),
		Script:     c.Script,
		Priority:   c.Priority,
		Verbose:    c.Verbose,
		Before:     c.Before,
		After:      c.After,
		BeforeInit: c.BeforeInit,
	}
}

// Command is one script of a customScripts step: the runtime that runs it,
// the script itself and the order and verbosity upstream gives it.
type Command struct {
	Runtime    string
	Script     string
	Priority   int
	Verbose    bool
	Before     bool
	After      bool
	BeforeInit bool
}

// ScheduleTemplate is one entry of a scheduleTemplates step: a template of the
// job's organization, by name, and the cron it runs on.
type ScheduleTemplate struct {
	Name     string
	Schedule string
}

// flowTypeYamlError is the type of the single step synthesized from a template
// that cannot be read. The executor fails the run with the flow's error.
const (
	TypeTerraformPlan        = "terraformPlan"
	TypeTerraformPlanDestroy = "terraformPlanDestroy"
	TypeTerraformApply       = "terraformApply"
	TypeTerraformDestroy     = "terraformDestroy"
	TypeApproval             = "approval"
	TypeCustomScripts        = "customScripts"
	TypeDisableWorkspace     = "disableWorkspace"
	TypePolicyEvaluation     = "policyEvaluation"
	TypeScheduleTemplates    = "scheduleTemplates"
	TypeYamlError            = "yamlError"
)

// YamlErrorStep is the step upstream seeds when a template's flow cannot be
// read, so the run fails with the message instead of running a default plan.
func YamlErrorStep(err error) Step {
	return Step{
		Number: 100,
		Type:   TypeYamlError,
		Name:   "Template Yaml Error, check API logs",
		Error:  err.Error(),
	}
}

// Parse decodes a template's TCL, the base64 of a YAML document with a flow
// list. An empty document, a flow without steps or a step without a positive
// number is an error: a run must not fall back to a plan when the template
// cannot be read.
func Parse(tcl *string) ([]Step, error) {
	if tcl == nil || strings.TrimSpace(*tcl) == "" {
		return nil, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(*tcl))
	if err != nil {
		return nil, errors.New("the template is not base64 TCL")
	}
	var document struct {
		Flow []struct {
			Type             string              `yaml:"type"`
			Name             string              `yaml:"name"`
			Step             int                 `yaml:"step"`
			Error            string              `yaml:"error"`
			IgnoreError      bool                `yaml:"ignoreError"`
			RequireSavedPlan bool                `yaml:"requireSavedPlan"`
			InputsEnv        map[string]string   `yaml:"inputsEnv"`
			InputsTerraform  map[string]string   `yaml:"inputsTerraform"`
			Team             string              `yaml:"team"`
			ImportCommands   *importCommandsYAML `yaml:"importCommands"`
			Commands         []commandYAML       `yaml:"commands"`
			OnFailure        []commandYAML       `yaml:"onFailure"`
			OnReject         []commandYAML       `yaml:"onReject"`
			Templates        []struct {
				Name     string `yaml:"name"`
				Schedule string `yaml:"schedule"`
			} `yaml:"templates"`
			Artifacts []string `yaml:"artifacts"`
		} `yaml:"flow"`
	}
	if err := yaml.Unmarshal(decoded, &document); err != nil {
		return nil, errors.New("the template is not a YAML flow")
	}
	if len(document.Flow) == 0 {
		return nil, errors.New("Yaml Template does not have any flow")
	}
	steps := make([]Step, 0, len(document.Flow))
	seen := make(map[int32]bool, len(document.Flow))
	for _, flow := range document.Flow {
		if flow.Step <= 0 {
			return nil, fmt.Errorf("flow step %d is not a positive number", flow.Step)
		}
		number := int32(flow.Step)
		if seen[number] {
			return nil, fmt.Errorf("flow names step %d more than once", flow.Step)
		}
		seen[number] = true
		name := strings.TrimSpace(flow.Name)
		if name == "" {
			name = "Running Step" + strconv.Itoa(flow.Step)
		}
		var commands []Command
		for _, command := range flow.Commands {
			commands = append(commands, command.toCommand())
		}
		var onFailure []Command
		for _, command := range flow.OnFailure {
			onFailure = append(onFailure, Command{
				Runtime:  strings.ToUpper(strings.TrimSpace(command.Runtime)),
				Script:   command.Script,
				Priority: command.Priority,
				Verbose:  command.Verbose,
			})
		}
		var onReject []Command
		for _, command := range flow.OnReject {
			onReject = append(onReject, Command{
				Runtime:  strings.ToUpper(strings.TrimSpace(command.Runtime)),
				Script:   command.Script,
				Priority: command.Priority,
				Verbose:  command.Verbose,
			})
		}
		var templates []ScheduleTemplate
		for _, template := range flow.Templates {
			templates = append(templates, ScheduleTemplate{
				Name:     strings.TrimSpace(template.Name),
				Schedule: strings.TrimSpace(template.Schedule),
			})
		}
		var imported *ImportCommands
		if flow.ImportCommands != nil {
			imported = &ImportCommands{
				Repository:      strings.TrimSpace(flow.ImportCommands.Repository),
				Folder:          strings.TrimSpace(flow.ImportCommands.Folder),
				Branch:          strings.TrimSpace(flow.ImportCommands.Branch),
				VcsID:           strings.TrimSpace(flow.ImportCommands.VcsID),
				InputsEnv:       flow.ImportCommands.InputsEnv,
				InputsTerraform: flow.ImportCommands.InputsTerraform,
			}
		}
		steps = append(steps, Step{
			Number:           number,
			Type:             strings.TrimSpace(flow.Type),
			Name:             name,
			Error:            flow.Error,
			Commands:         commands,
			OnFailure:        onFailure,
			OnReject:         onReject,
			Templates:        templates,
			Artifacts:        flow.Artifacts,
			ImportCommands:   imported,
			IgnoreError:      flow.IgnoreError,
			RequireSavedPlan: flow.RequireSavedPlan,
			InputsEnv:        flow.InputsEnv,
			InputsTerraform:  flow.InputsTerraform,
			Team:             strings.TrimSpace(flow.Team),
		})
	}
	return steps, nil
}

// ParseCommands decodes a commands.yaml document, the file a step's
// importCommands repository holds in its folder, into the scripts the step
// runs. Upstream parses the same file into its CommandConfig.
func ParseCommands(document []byte) ([]Command, error) {
	var contents struct {
		Commands []commandYAML `yaml:"commands"`
	}
	if err := yaml.Unmarshal(document, &contents); err != nil {
		return nil, errors.New("the imported commands file is not a YAML document")
	}
	commands := make([]Command, 0, len(contents.Commands))
	for _, command := range contents.Commands {
		commands = append(commands, command.toCommand())
	}
	return commands, nil
}

// IsPlanOnly reports whether every step of a flow plans, as upstream's
// isTemplatePlanOnly does. A missing or unreadable flow is not plan-only, so a
// run that could not be read is refused by the branch policy.
func IsPlanOnly(tcl *string) bool {
	steps, err := Parse(tcl)
	if err != nil || len(steps) == 0 {
		return false
	}
	for _, step := range steps {
		if step.Type != TypeTerraformPlan && step.Type != TypeTerraformPlanDestroy {
			return false
		}
	}
	return true
}

// Destruction says whether a flow destroys and whether an approval comes
// first, mirroring upstream's TclService.Destroys.
type Destruction int

const (
	DestructionNo Destruction = iota
	DestructionAfterApproval
	DestructionWithoutApproval
)

// TemplateDestroys reports how a flow destroys. A step destroys on a
// terraformDestroy, or on a terraformApply after a terraformPlanDestroy (the
// shape of the CLI destroy template). A flow that cannot be read counts as
// destroying without approval, because the answer decides who may start the
// run. A job without a flow has nothing to run and destroys nothing.
func TemplateDestroys(tcl *string) Destruction {
	if tcl == nil || strings.TrimSpace(*tcl) == "" {
		return DestructionNo
	}
	steps, err := Parse(tcl)
	if err != nil {
		return DestructionWithoutApproval
	}
	sort.Slice(steps, func(i, j int) bool { return steps[i].Number < steps[j].Number })
	approved := false
	destroyPlanned := false
	destroys := false
	for _, step := range steps {
		switch step.Type {
		case "":
			return DestructionWithoutApproval
		case TypeApproval:
			approved = true
		case TypeTerraformPlanDestroy:
			destroyPlanned = true
		case TypeTerraformDestroy:
			if !approved {
				return DestructionWithoutApproval
			}
			destroys = true
		case TypeTerraformApply:
			if destroyPlanned {
				if !approved {
					return DestructionWithoutApproval
				}
				destroys = true
			}
		}
	}
	if destroys {
		return DestructionAfterApproval
	}
	return DestructionNo
}

// AppliesWithoutApproval reports whether a flow applies (not destroys) with no
// approval step in front of the apply, mirroring upstream's method of the same
// name. A flow that cannot be read counts as one that does, because the answer
// decides who may start the run. A job without a flow has nothing to run.
func AppliesWithoutApproval(tcl *string) bool {
	if tcl == nil || strings.TrimSpace(*tcl) == "" {
		return false
	}
	steps, err := Parse(tcl)
	if err != nil {
		return true
	}
	sort.Slice(steps, func(i, j int) bool { return steps[i].Number < steps[j].Number })
	approved := false
	destroyPlanned := false
	for _, step := range steps {
		switch step.Type {
		case "":
			return true
		case TypeApproval:
			approved = true
		case TypeTerraformPlanDestroy:
			destroyPlanned = true
		case TypeTerraformApply:
			if !destroyPlanned && !approved {
				return true
			}
		}
	}
	return false
}

// TypeForStep returns the flow type of the given step number, or "" when the
// job has no template TCL. It is how the executor picks the command instead of
// assuming the step numbers.
func TypeForStep(tcl *string, number int32) (Step, bool, error) {
	steps, err := Parse(tcl)
	if err != nil {
		return Step{}, false, err
	}
	for _, step := range steps {
		if step.Number == number {
			return step, true, nil
		}
	}
	return Step{}, false, nil
}

// DefaultSteps is the plan, approval and apply flow used when a job has no
// template TCL, as upstream's Terraform-Plan-and-Apply template seeds it.
func DefaultSteps() []Step {
	return []Step{
		{Number: 100, Type: TypeTerraformPlan, Name: "Terraform Plan"},
		{Number: 150, Type: TypeApproval, Name: "Approve Plan"},
		{Number: 200, Type: TypeTerraformApply, Name: "Terraform Apply"},
	}
}

// CreateSteps writes one pending step per flow entry, in flow order.
func CreateSteps(ctx context.Context, querier store.Querier, jobID int64, steps []Step) error {
	for _, step := range steps {
		name := step.Name
		status := "pending"
		if _, err := querier.CreateStep(ctx, store.CreateStepParams{
			ID:         uuid.NewString(),
			JobID:      jobID,
			StepNumber: step.Number,
			Name:       &name,
			Status:     &status,
			LogStatus:  &status,
		}); err != nil {
			return err
		}
	}
	return nil
}

// Seed parses a job's TCL and returns the steps to create: the flow's own
// steps, a single yamlError step when the template cannot be read, or the
// default plan/approval/apply flow when the job has no TCL at all.
func Seed(tcl *string) []Step {
	steps, err := Parse(tcl)
	if err != nil {
		return []Step{YamlErrorStep(err)}
	}
	if steps == nil {
		return DefaultSteps()
	}
	return steps
}
