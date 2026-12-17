#!/usr/bin/env bash
#
# Browser end-to-end journey against a built UI, upstream or the console:
# Dex login, organization, project, CLI-driven workspace, variable, a run with
# live and archived logs, and a duplicate-name failure.
#
#   TERRAKUBE_E2E_UI_DIR=/path/to/ui/build ./scripts/ui-e2e.sh
#
# The build is either the upstream React UI (`yarn build` in terrakube/ui) or
# the console (`bun run build` in terrakube-ui). The script
# starts Postgres/Redis/MinIO if needed, migrates, then runs Dex, a fixture
# release index, the API (serving the UI), and the executor with a fake
# Terraform. It refuses to start when something already listens on its ports,
# so stop a running API or executor first.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO="${GO:-go}"
BASE="${TERRAKUBE_E2E_BASE_URL:-http://localhost:8080}"
BASE="${BASE%/}"
UI_DIR="${TERRAKUBE_E2E_UI_DIR:-$ROOT/../terrakube/ui/build}"
DEX_PORT=5556
RELEASES_PORT=8099
TMP="$(mktemp -d)"
DEX_CONTAINER="terrakube-e2e-dex"
PIDS=()

fail() {
  echo "FAIL: $*" >&2
  exit 2
}

cleanup() {
  local status=$?
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  podman rm -f "$DEX_CONTAINER" >/dev/null 2>&1 || true
  if ((status != 0)); then
    echo "--- api.log ---" >&2; tail -20 "$TMP/api.log" 2>/dev/null >&2 || true
    echo "--- executor.log ---" >&2; tail -20 "$TMP/executor.log" 2>/dev/null >&2 || true
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

command -v podman >/dev/null || fail "podman is required"
command -v node >/dev/null || fail "node is required"
command -v npx >/dev/null || fail "npx is required"
command -v python3 >/dev/null || fail "python3 is required (release index fixture)"
[[ -f "$UI_DIR/index.html" ]] || fail "set TERRAKUBE_E2E_UI_DIR to a built UI directory (no index.html in $UI_DIR)"

if curl -fsS -m 1 "$BASE/healthz" >/dev/null 2>&1; then
  fail "something already answers $BASE/healthz; stop it first"
fi
if curl -fsS -m 1 "http://localhost:${DEX_PORT}/dex/.well-known/openid-configuration" >/dev/null 2>&1; then
  fail "something already listens on port ${DEX_PORT}; stop it first"
fi
if curl -fsS -m 1 "http://localhost:${RELEASES_PORT}/terraform-index.json" >/dev/null 2>&1; then
  fail "something already listens on port ${RELEASES_PORT}; stop it first"
fi

echo "Starting services and applying migrations"
"$ROOT/scripts/dev-services.sh" up >/dev/null
(cd "$ROOT" && "$GO" run ./cmd/migrate)

echo "Building the API and executor"
(cd "$ROOT" && "$GO" build -o "$TMP/terrakube-api" ./cmd/api)
(cd "$ROOT" && "$GO" build -o "$TMP/terrakube-executor" ./cmd/executor)

echo "Serving the release index fixtures on :${RELEASES_PORT}"
python3 -m http.server "$RELEASES_PORT" --bind 127.0.0.1 --directory "$ROOT/e2e/ui/fixtures" \
  >"$TMP/releases.log" 2>&1 &
PIDS+=($!)

echo "Starting Dex on :${DEX_PORT}"
podman rm -f "$DEX_CONTAINER" >/dev/null 2>&1 || true
podman run -d --name "$DEX_CONTAINER" \
  -p "${DEX_PORT}:${DEX_PORT}" \
  -v "$ROOT/e2e/ui/dex/config.yaml:/etc/dex/config.yaml:ro" \
  ghcr.io/dexidp/dex:v2.45.0 dex serve /etc/dex/config.yaml >/dev/null

for _ in $(seq 1 60); do
  curl -fsS -m 1 "http://localhost:${DEX_PORT}/dex/.well-known/openid-configuration" >/dev/null 2>&1 && break
  sleep 0.5
done
curl -fsS -m 1 "http://localhost:${DEX_PORT}/dex/.well-known/openid-configuration" >/dev/null 2>&1 ||
  fail "Dex did not become ready"

echo "Starting the API on $BASE with the UI from $UI_DIR"
TERRAKUBE_AUTH_TOKEN=dev-token \
TERRAKUBE_DEX_ENABLED=true \
TERRAKUBE_DEX_ISSUER_URL="http://localhost:${DEX_PORT}/dex" \
TERRAKUBE_DEX_CLIENT_ID=terrakube-app \
TERRAKUBE_UI_DIR="$UI_DIR" \
TERRAKUBE_TERRAFORM_RELEASES_URL="http://localhost:${RELEASES_PORT}/terraform-index.json" \
TERRAKUBE_TOFU_RELEASES_URL="http://localhost:${RELEASES_PORT}/tofu-releases.json" \
  "$TMP/terrakube-api" >"$TMP/api.log" 2>&1 &
PIDS+=($!)

for _ in $(seq 1 60); do
  curl -fsS -m 1 "$BASE/healthz" >/dev/null 2>&1 && break
  sleep 0.5
done
curl -fsS -m 1 "$BASE/healthz" >/dev/null 2>&1 || fail "the API did not become healthy"

echo "Starting the executor with the fake Terraform"
TERRAKUBE_AUTH_TOKEN=dev-token \
TERRAKUBE_EXECUTOR_BINARY="$ROOT/e2e/ui/fake-terraform.sh" \
  "$TMP/terrakube-executor" >"$TMP/executor.log" 2>&1 &
PIDS+=($!)

for _ in $(seq 1 30); do
  curl -fsS -m 1 "http://localhost:8081/healthz" >/dev/null 2>&1 && break
  sleep 0.5
done
curl -fsS -m 1 "http://localhost:8081/healthz" >/dev/null 2>&1 || fail "the executor did not become healthy"

if [[ ! -d "$ROOT/e2e/ui/node_modules" ]]; then
  echo "Installing the Playwright package"
  (cd "$ROOT/e2e/ui" && npm ci)
fi

echo "Running the browser journey"
cd "$ROOT/e2e/ui"
TERRAKUBE_E2E_BASE_URL="$BASE" npx playwright test --reporter=list "$@"
