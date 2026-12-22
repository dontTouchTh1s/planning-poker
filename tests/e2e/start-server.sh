#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."

PORT="${PP_E2E_PORT:-18080}"
DB_DIR=".e2e"
DB_PATH="$DB_DIR/planning-poker.db"

rm -rf "$DB_DIR"
mkdir -p "$DB_DIR"

go build -o "$DB_DIR/planning-poker" .

exec env \
  PP_ADDR="127.0.0.1:$PORT" \
  PP_DB_PATH="$DB_PATH" \
  PP_LOG_LEVEL="warn" \
  "$DB_DIR/planning-poker"
