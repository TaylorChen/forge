#!/usr/bin/env bash
set -euo pipefail

# Generate default project name if not provided
if [[ $# -ge 1 && -n "${1}" ]]; then
  PROJECT="${1}"
else
  PROJECT="forge_demo"
fi
MODULE="github.com/example/${PROJECT}"

# Determine repo root (directory of this script)
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" &>/dev/null && pwd)"
WORK_DIR="$(pwd)"

cd "${SCRIPT_DIR}" && go build ./... | cat && go install ./cmd/forge | cat && cd "${WORK_DIR}" && rm -rf "${PROJECT}" && FORGE_REPLACE="${SCRIPT_DIR}" $(go env GOPATH)/bin/forge new "${PROJECT}" --module "${MODULE}" --with-db --with-redis --with-docker --with-k8s && cd "${PROJECT}" && go mod tidy | cat && go build ./... | cat


