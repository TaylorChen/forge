#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
export FORGE_REPLACE="$ROOT_DIR"

echo "[1/4] Build framework"
(cd "$ROOT_DIR" && go build ./...)

echo "[2/4] Install CLI"
(cd "$ROOT_DIR" && go install ./cmd/forge)

APP_DIR="$ROOT_DIR/_forge_testapp"
rm -rf "$APP_DIR"

echo "[3/4] Generate test app with local replace"
forge new "$(basename "$APP_DIR")" --module github.com/example/_forge_testapp --with-db --with-redis --with-docker --with-k8s

echo "[4/4] Tidy and build test app"
(cd "$APP_DIR" && go mod tidy && go build ./...)

echo "OK: validation passed"


