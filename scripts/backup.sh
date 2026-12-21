#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

DB_PATH="${PP_DB_PATH:-data/planning-poker.db}"
BACKUP_DIR="${1:-backups}"
BIN="${PP_BIN:-./planning-poker}"

if [ ! -f "$DB_PATH" ]; then
  echo "Database not found: $DB_PATH" >&2
  exit 1
fi

mkdir -p "$BACKUP_DIR"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
OUT="$BACKUP_DIR/planning-poker-$STAMP.db"

if [ -x "$BIN" ]; then
  PP_DB_PATH="$DB_PATH" "$BIN" backup "$OUT"
elif command -v go >/dev/null 2>&1; then
  PP_DB_PATH="$DB_PATH" go run . backup "$OUT"
else
  echo "Build the server binary or install Go to run a consistent online backup." >&2
  exit 1
fi

echo "$OUT"
