#!/usr/bin/env bash
#
# Acceptance test for the upstream Terraform provider against this API. Runs
# the real provider's organization, project, workspace and variable resources
# with Terraform or OpenTofu, checks the result through the management API and
# then destroys it.
#
#   TERRAKUBE_AUTH_TOKEN=dev-token ./scripts/provider-acceptance.sh
#
# Environment:
#   TERRAKUBE_API_URL              default http://localhost:8080
#   TERRAKUBE_AUTH_TOKEN           bearer token (required when auth is on)
#   TERRAKUBE_ACCEPTANCE_BINARY    terraform or tofu; defaults to whichever is installed
#   TERRAKUBE_PROVIDER_VERSION     provider constraint, default ">= 0.28"
#
# Requires a running API and jq. The provider is downloaded from the public
# registry on first run.
set -euo pipefail
# Terraform prints a plan diff; keep the decimal separator stable.
export LC_ALL=C

ROOT="${TERRAKUBE_API_URL:-http://localhost:8080}"
ROOT="${ROOT%/}"
TOKEN="${TERRAKUBE_AUTH_TOKEN:-}"

command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }

BIN="${TERRAKUBE_ACCEPTANCE_BINARY:-}"
if [[ -z "$BIN" ]]; then
  if command -v terraform >/dev/null; then BIN=terraform; else BIN=tofu; fi
fi
command -v "$BIN" >/dev/null || { echo "terraform or tofu is required" >&2; exit 1; }

auth=()
if [[ -n "$TOKEN" ]]; then
  auth=(-H "Authorization: Bearer ${TOKEN}")
fi
json=(-H "Content-Type: application/vnd.api+json")

echo "Provider acceptance with $("$BIN" version | head -1)"

workdir=$(mktemp -d)
org_name="acceptance-$(date +%s)"
cleanup() {
  (cd "$workdir" && "$BIN" destroy -auto-approve -input=false >/dev/null 2>&1) || true
  rm -rf "$workdir"
}
trap cleanup EXIT

cat > "${workdir}/main.tf" <<EOF
terraform {
  required_providers {
    terrakube = {
      # The explicit registry host lets OpenTofu resolve a provider that is
      # only published on registry.terraform.io.
      source  = "registry.terraform.io/terrakube-io/terrakube"
      version = "${TERRAKUBE_PROVIDER_VERSION:->= 0.28}"
    }
  }
}

provider "terrakube" {}

resource "terrakube_organization" "acceptance" {
  name           = "${org_name}"
  description    = "provider acceptance"
  execution_mode = "remote"
}

resource "terrakube_project" "acceptance" {
  organization_id = terrakube_organization.acceptance.id
  name            = "acceptance-project"
  description     = "project created by the provider"
}

resource "terrakube_workspace_cli" "acceptance" {
  organization_id = terrakube_organization.acceptance.id
  project_id      = terrakube_project.acceptance.id
  name            = "acceptance-workspace"
  execution_mode  = "remote"
  iac_type        = "terraform"
  iac_version     = "1.9.8"
}

resource "terrakube_workspace_variable" "region" {
  organization_id = terrakube_organization.acceptance.id
  workspace_id    = terrakube_workspace_cli.acceptance.id
  key             = "region"
  value           = "eu-west-1"
  description     = "acceptance region"
  category        = "ENV"
  sensitive       = false
  hcl             = false
}

output "organization_id" {
  value = terrakube_organization.acceptance.id
}

output "workspace_id" {
  value = terrakube_workspace_cli.acceptance.id
}
EOF

export TERRAKUBE_ENDPOINT="${ROOT}"
export TERRAKUBE_TOKEN="${TOKEN}"
export TF_IN_AUTOMATION=1

terraform_run() {
  (cd "$workdir" && "$BIN" "$@")
}

echo "Applying the provider's resources..."
terraform_run init -backend=false -input=false >/dev/null
terraform_run apply -auto-approve -input=false >/dev/null

org_id=$(terraform_run output -raw organization_id)
ws_id=$(terraform_run output -raw workspace_id)
[[ -n "$org_id" && -n "$ws_id" ]] || { echo "FAIL: provider outputs" >&2; exit 1; }

got_org=$(curl -fsS "${auth[@]}" "${json[@]}" "${ROOT}/api/v1/organization/${org_id}" | jq -r '.data.attributes.name')
[[ "$got_org" == "$org_name" ]] || { echo "FAIL: organization name ${got_org}" >&2; exit 1; }

got_ws=$(curl -fsS "${auth[@]}" "${json[@]}" "${ROOT}/api/v1/workspace/${ws_id}")
[[ $(jq -r '.data.attributes.name' <<<"$got_ws") == "acceptance-workspace" ]] || { echo "FAIL: workspace name" >&2; exit 1; }
[[ $(jq -r '.data.relationships.project.data.id' <<<"$got_ws") != "null" ]] || { echo "FAIL: workspace project" >&2; exit 1; }

variable=$(curl -fsS "${auth[@]}" "${json[@]}" "${ROOT}/api/v1/workspace/${ws_id}/variable" | jq -r '.data[0].attributes.key + "=" + .data[0].attributes.value')
[[ "$variable" == "region=eu-west-1" ]] || { echo "FAIL: variable ${variable}" >&2; exit 1; }

# A second plan must be empty: the provider's read path has to agree with what
# it wrote, or every apply would show spurious changes.
if ! terraform_run plan -detailed-exitcode -input=false >/dev/null; then
  echo "FAIL: the provider reported drift after apply" >&2
  exit 1
fi

echo "ok: provider created and read back organization ${org_id}, workspace ${ws_id} and its variable"
