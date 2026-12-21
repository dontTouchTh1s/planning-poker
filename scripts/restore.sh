#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

if [ $# -lt 1 ]; then
  echo "usage: $0 <backup-file>" >&2
  exit 2
fi

BACKUP="$1"
DB_PATH="${PP_DB_PATH:-data/planning-poker.db}"
PID_FILE=".planning-poker.pid"

if [ ! -f "$BACKUP" ]; then
  echo "Backup file not found: $BACKUP" >&2
  exit 1
fi

if [ -f "$PID_FILE" ]; then
  PID="$(cat "$PID_FILE" 2>/dev/null || true)"
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    echo "Stop the server before restoring (PID $PID is running)." >&2
    exit 1
  fi
fi
if pgrep -f '(^|/)planning-poker$' >/dev/null 2>&1; then
  echo "Stop the planning-poker process before restoring." >&2
  exit 1
fi

mkdir -p "$(dirname "$DB_PATH")"
if [ -f "$DB_PATH" ]; then
  cp "$DB_PATH" "$DB_PATH.pre-restore.$(date -u +%Y%m%dT%H%M%SZ)"
fi
cp "$BACKUP" "$DB_PATH.tmp"
mv "$DB_PATH.tmp" "$DB_PATH"
echo "Restored $DB_PATH from $BACKUP"
