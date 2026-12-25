#!/usr/bin/env bash
# Lint, unit-test and schema-validate the Terrakube chart. Requires helm,
# helm-unittest and kubeconform on PATH.
set -euo pipefail

chart="${1:-deploy/helm/terrakube}"
secret="existingSecret=terrakube-secrets"

helm lint --strict --set "$secret" "$chart"
helm unittest "$chart"

render() {
  helm template terrakube "$chart" --namespace terrakube "$@"
}

validate() {
  kubeconform -strict -summary -kubernetes-version 1.32.0
}

render --set "$secret" | validate
render --set "$secret" --set backup.enabled=true \
  --set executor.enabled=false --set registry.enabled=false | validate
render --set "$secret" --set rotatekeys.enabled=true \
  --set postgres.enabled=false --set storage.type=local | validate
