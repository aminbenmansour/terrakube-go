#!/usr/bin/env bash
#
# Load test for the UI fan-out and parallel CLI paths. Requires a running API
# and jq.
#
#   TERRAKUBE_AUTH_TOKEN=dev-token ./scripts/load-test.sh
#
# Environment:
#   TERRAKUBE_API_URL            default http://localhost:8080
#   TERRAKUBE_AUTH_TOKEN         bearer token (required when auth is on)
#   TERRAKUBE_LOAD_REQUESTS      requests per target, default 400
#   TERRAKUBE_LOAD_CONCURRENCY   parallel requests, default 20
#
# The script creates a throwaway organization, project and workspace, so run it
# against a test stack. It removes them on exit. The server's default limit
# (200 requests/s with a 400 burst) throttles this synthetic run with 429s;
# start the API with TERRAKUBE_RATE_LIMIT=0 to measure raw capacity instead.
set -euo pipefail
# awk's decimal separator must be '.', or the rates print as 684,9.
export LC_ALL=C

BASE="${TERRAKUBE_API_URL:-http://localhost:8080}"
BASE="${BASE%/}"
TOKEN="${TERRAKUBE_AUTH_TOKEN:-}"
REQUESTS="${TERRAKUBE_LOAD_REQUESTS:-400}"
CONCURRENCY="${TERRAKUBE_LOAD_CONCURRENCY:-20}"

command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }

auth=()
if [[ -n "$TOKEN" ]]; then
  auth=(-H "Authorization: Bearer ${TOKEN}")
fi
json=(-H "Content-Type: application/vnd.api+json")

echo "Waiting for ${BASE}..."
for _ in $(seq 1 30); do
  if curl -fsS "${BASE}/healthz" >/dev/null 2>&1; then break; fi
  sleep 0.5
done

name="load-$(date +%s)"
org_id=$(curl -fsS "${auth[@]}" "${json[@]}" -X POST "${BASE}/api/v1/organization" -d "{
  \"data\": {\"type\": \"organization\", \"attributes\": {\"name\": \"${name}\"}}
}" | jq -r '.data.id')
[[ -n "$org_id" && "$org_id" != "null" ]] || { echo "FAIL: create organization" >&2; exit 1; }

cleanup() {
  curl -s -o /dev/null -X DELETE "${auth[@]}" "${json[@]}" "${BASE}/api/v1/organization/${org_id}" || true
}
trap cleanup EXIT

project_id=$(curl -fsS "${auth[@]}" "${json[@]}" -X POST "${BASE}/api/v1/organization/${org_id}/project" -d '{
  "data": {"type": "project", "attributes": {"name": "load-project"}}
}' | jq -r '.data.id')
for i in $(seq 1 5); do
  curl -fsS "${auth[@]}" "${json[@]}" -X POST "${BASE}/api/v1/organization/${org_id}/workspace" -d "{
    \"data\": {
      \"type\": \"workspace\",
      \"attributes\": {\"name\": \"load-workspace-${i}\", \"iacType\": \"terraform\"},
      \"relationships\": {\"project\": {\"data\": {\"type\": \"project\", \"id\": \"${project_id}\"}}}
    }
  }" >/dev/null
done
echo "Seeded ${name} with 5 workspaces"

# The three shapes a page load and `terraform plan` actually produce: the
# management list, the UI's GraphQL page, and the TFE workspace list.
export BASE ORG_NAME="$name" ORG_ID="$org_id" TOKEN
export GQL="{\"query\":\"query(\$ids:[String]){ organization(ids:\$ids){ edges{ node{ id name workspace(first:50){ edges{ node{ id name project{edges{node{id}}} } } pageInfo{ totalRecords } } } } } }\",\"variables\":{\"ids\":[\"${org_id}\"]}}"

run_one() {
  local target=$1 auth=()
  [[ -n "${TOKEN}" ]] && auth=(-H "Authorization: Bearer ${TOKEN}")
  case "${target}" in
    rest)
      curl -s -o /dev/null -w '%{http_code} %{time_total}\n' "${auth[@]}" "${BASE}/api/v1/organization" || true ;;
    graphql)
      curl -s -o /dev/null -w '%{http_code} %{time_total}\n' "${auth[@]}" \
        -H "Content-Type: application/json" -d "${GQL}" "${BASE}/graphql/api/v1" || true ;;
    tfe)
      curl -s -o /dev/null -w '%{http_code} %{time_total}\n' "${auth[@]}" \
        -H "Content-Type: application/vnd.api+json" \
        "${BASE}/remote/tfe/v2/organizations/${ORG_NAME}/workspaces?page%5Bsize%5D=20" || true ;;
  esac
}
export -f run_one

out=$(mktemp -d)
trap 'cleanup; rm -rf "$out"' EXIT

for target in rest graphql tfe; do
  echo "== ${target}: ${REQUESTS} requests, ${CONCURRENCY} in flight"
  start=$(date +%s.%N)
  seq 1 "${REQUESTS}" | xargs -P "${CONCURRENCY}" -I{} bash -c 'run_one "$1"' _ "${target}" > "${out}/${target}"
  elapsed=$(awk -v s="${start}" -v e="$(date +%s.%N)" 'BEGIN { printf "%.3f", e - s }')

  awk -v requests="${REQUESTS}" -v elapsed="${elapsed}" '
    { code[$1]++; sum += $2 }
    END {
      n = requests
      printf "   %d ok, %d failed", code[200], n - code[200]
      for (c in code) if (c != 200) printf ", %d x %s", code[c], c
      printf "\n"
    }' "${out}/${target}"

  p95=$(sort -n -k2 "${out}/${target}" | awk -v n="${REQUESTS}" 'NR == int(n * 0.95) { print $2; exit }')
  max=$(sort -n -k2 "${out}/${target}" | tail -1 | awk '{ print $2 }')
  mean=$(awk '{ sum += $2 } END { printf "%.3f", sum / NR }' "${out}/${target}")
  awk -v elapsed="${elapsed}" -v mean="${mean}" -v p95="${p95}" -v max="${max}" -v requests="${REQUESTS}" \
    'BEGIN { printf "   %.1f req/s, mean %.0f ms, p95 %.0f ms, max %.0f ms\n", requests / elapsed, mean * 1000, p95 * 1000, max * 1000 }'

  if awk '$1 >= 500 { exit 0 } END { exit 1 }' "${out}/${target}"; then
    echo "FAIL: ${target} returned a server error" >&2
    exit 1
  fi
done
