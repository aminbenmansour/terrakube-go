package registry

import (
	"errors"
	"strings"
	"testing"
)

const hclModule = `# A comment with a brace { that must not open anything
terraform {
  required_providers {
    aws = { source = "hashicorp/aws", version = ">= 5.0" }
  }
}

variable "name" {
  type        = string
  description = "Bucket name, may contain \"quotes\""
  default     = "acme-${var.env}-logs" // trailing comment }
}

variable "tags" {
  type = object({
    team = string
    cost = optional(number, 0)
  })
  description = <<-EOT
    Tags applied to every resource.
    One } brace inside the heredoc.
  EOT
  default = {
    team = "platform"
  }

  validation {
    condition     = length(var.tags.team) > 0
    error_message = "team is required"
  }
}

variable "interp" {
  type    = string
  default = "${lookup(var.m, "k")} and %{ if true }x%{ endif }"
}

output "arn" {
  description = "The bucket ARN"
  value       = aws_s3_bucket.this.arn
}

resource "aws_s3_bucket" "this" {
  bucket = var.name
}

resource "aws_s3_bucket_policy" "this" {
  bucket = aws_s3_bucket.this.id
  policy = jsonencode({ Statement = [] })
}

data "aws_caller_identity" "current" {}

locals {
  suffix = "}"
}
`

func TestTopLevelBlocksFindsEveryBlockWithItsLabels(t *testing.T) {
	blocks, err := topLevelBlocks(hclModule)
	if err != nil {
		t.Fatalf("topLevelBlocks: %v", err)
	}
	var types []string
	for _, block := range blocks {
		types = append(types, block.typ)
	}
	want := []string{"terraform", "variable", "variable", "variable", "output", "resource", "resource", "data", "locals"}
	if strings.Join(types, ",") != strings.Join(want, ",") {
		t.Fatalf("types = %v, want %v", types, want)
	}
	if got := blocks[5].labels; strings.Join(got, ",") != "aws_s3_bucket,this" {
		t.Errorf("resource labels = %v", got)
	}
	if got := blocks[6].label(1); got != "this" {
		t.Errorf("second resource label = %q", got)
	}
	if got := strings.Join(blocks[7].labels, ","); got != "aws_caller_identity,current" {
		t.Errorf("data labels = %q", got)
	}
}

func TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(t *testing.T) {
	blocks, err := topLevelBlocks(hclModule)
	if err != nil {
		t.Fatalf("topLevelBlocks: %v", err)
	}
	attributes, err := blockAttributes(blocks[2].body)
	if err != nil {
		t.Fatalf("blockAttributes: %v", err)
	}
	if len(attributes) != 3 {
		t.Fatalf("attributes = %v, want type, description, default", attributes)
	}
	if got := attributes["type"]; !strings.HasPrefix(got, "object({") || !strings.HasSuffix(got, "})") || !strings.Contains(got, "optional(number, 0)") {
		t.Errorf("type = %q", got)
	}
	if got := attributes["default"]; got != "{\n    team = \"platform\"\n  }" {
		t.Errorf("default = %q", got)
	}
	if got := unquote(attributes["description"]); got != "Tags applied to every resource.\nOne } brace inside the heredoc." {
		t.Errorf("description = %q", got)
	}
}

func TestStringsWithTemplatesAndEscapesDoNotBreakNesting(t *testing.T) {
	blocks, err := topLevelBlocks(hclModule)
	if err != nil {
		t.Fatalf("topLevelBlocks: %v", err)
	}
	name, _ := blockAttributes(blocks[1].body)
	interp, _ := blockAttributes(blocks[3].body)
	if got := unquote(name["description"]); got != `Bucket name, may contain "quotes"` {
		t.Errorf("description = %q", got)
	}
	if got := name["default"]; got != `"acme-${var.env}-logs"` {
		t.Errorf("default = %q", got)
	}
	if got := interp["default"]; got != `"${lookup(var.m, "k")} and %{ if true }x%{ endif }"` {
		t.Errorf("template default = %q", got)
	}
}

func TestAcceptsUnquotedAndMixedBlockLabels(t *testing.T) {
	blocks, err := topLevelBlocks(`variable region { default = "eu" }
output region { value = var.region }
resource null_resource "example" {}
`)
	if err != nil {
		t.Fatalf("topLevelBlocks: %v", err)
	}
	if len(blocks) != 3 {
		t.Fatalf("blocks = %d, want 3", len(blocks))
	}
	if got := strings.Join(blocks[0].labels, ","); got != "region" {
		t.Errorf("variable labels = %q", got)
	}
	if got := strings.Join(blocks[1].labels, ","); got != "region" {
		t.Errorf("output labels = %q", got)
	}
	if got := strings.Join(blocks[2].labels, ","); got != "null_resource,example" {
		t.Errorf("resource labels = %q", got)
	}
}

func TestTemplatesPreserveExpressionsAndFollowingBlocks(t *testing.T) {
	expressions := []string{
		`"${replace("}", "x", "y")}"`,
		`"$${"`,
		`"%%{"`,
		`"${jsonencode({ a = "}", b = "${var.name}" })}"`,
		`"%{ if var.name == "}" }yes%{ endif }"`,
		`"${ /* } */ var.name}"`,
		"\"${\nvar.name // }\n}\"",
	}
	for _, expression := range expressions {
		source := "locals {\n value = " + expression + "\n}\n" +
			"variable \"region\" { default = \"eu\" }\n" +
			"output \"region\" { value = var.region }\n"
		blocks, err := topLevelBlocks(source)
		if err != nil {
			t.Fatalf("%s: topLevelBlocks: %v", expression, err)
		}
		var types []string
		for _, block := range blocks {
			types = append(types, block.typ)
		}
		if got := strings.Join(types, ","); got != "locals,variable,output" {
			t.Fatalf("%s: types = %q", expression, got)
		}
		locals, _ := blockAttributes(blocks[0].body)
		if got := locals["value"]; got != expression {
			t.Errorf("%s: value = %q", expression, got)
		}
		variable, _ := blockAttributes(blocks[1].body)
		if got := variable["default"]; got != `"eu"` {
			t.Errorf("%s: default = %q", expression, got)
		}
	}
}

func TestUnquoteLeavesNonStringExpressionsAlone(t *testing.T) {
	if got := unquote("list(string)"); got != "list(string)" {
		t.Errorf("unquote = %q", got)
	}
	if got := unquote(`"a\\b"`); got != `a\b` {
		t.Errorf("unquote escape = %q", got)
	}
}

func TestIndentedHeredocKeepsRelativeIndentation(t *testing.T) {
	got := unquote("<<-EOT\n    object({\n      id = string\n\n    })\n  EOT")
	if got != "object({\n  id = string\n\n})" {
		t.Errorf("indented heredoc = %q", got)
	}
	if got := unquote("<<EOT\n  kept\nEOT"); got != "  kept" {
		t.Errorf("heredoc = %q", got)
	}
}

func TestUnquoteResolvesEscapesInOnePass(t *testing.T) {
	if got := unquote(`"C:\\new\\tmp"`); got != `C:\new\tmp` {
		t.Errorf("escaped backslash = %q", got)
	}
	if got := unquote(`"a\tb\r\nc"`); got != "a\tb\r\nc" {
		t.Errorf("escapes = %q", got)
	}
	if got := unquote(`"\u00e9 \U0001F600"`); got != "é 😀" {
		t.Errorf("unicode escapes = %q", got)
	}
	if got := unquote(`"\u+0e9 \x \"`); got != `\u+0e9 \x \` {
		t.Errorf("malformed escapes = %q", got)
	}
}

func TestQuotedHeredocMarkerStillEndsTheHeredoc(t *testing.T) {
	source := "variable \"a\" {\n  description = <<-\"EOT\"\n    text\n  EOT\n}\nvariable \"b\" {}\n"
	blocks, err := topLevelBlocks(source)
	if err != nil {
		t.Fatalf("topLevelBlocks: %v", err)
	}
	if len(blocks) != 2 || blocks[0].label(0) != "a" || blocks[1].label(0) != "b" {
		t.Fatalf("blocks = %+v", blocks)
	}
}

func TestDeepNestingIsRejected(t *testing.T) {
	for _, source := range []string{
		strings.Repeat("a {", 20_000),
		`x = "` + strings.Repeat(`${"`, 20_000),
	} {
		if _, err := topLevelBlocks(source); !errors.Is(err, ErrHCLTooDeep) {
			t.Errorf("error = %v, want ErrHCLTooDeep", err)
		}
	}
	ok := strings.Repeat("a {", maxHCLNestingDepth) + strings.Repeat("}", maxHCLNestingDepth)
	blocks, err := topLevelBlocks(ok)
	if err != nil || len(blocks) != 1 {
		t.Errorf("depth %d: blocks = %d, err = %v", maxHCLNestingDepth, len(blocks), err)
	}
}
