#!/usr/bin/env bash
# Lint, unit-test and schema-validate the Terrakube chart. Requires helm,
# helm-unittest and kubeconform on PATH.
set -euo pipefail

chart="${1:-deploy/helm/terrakube}"
values=(--set existingSecret=terrakube-secrets)

helm lint --strict "${values[@]}" "$chart"
helm unittest "$chart"

render() {
  helm template terrakube "$chart" --namespace terrakube "$@"
}

validate() {
  kubeconform -strict -summary -kubernetes-version 1.32.0
}

render "${values[@]}" | validate
render "${values[@]}" --set backup.enabled=true \
  --set executor.enabled=false --set registry.enabled=false | validate
render "${values[@]}" --set rotatekeys.enabled=true \
  --set postgres.enabled=false --set storage.type=local | validate
