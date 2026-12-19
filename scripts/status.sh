#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

PORT="${PORT:-8080}"
PID_FILE=".planning-poker.pid"

if [ -f "$PID_FILE" ]; then
  PID="$(cat "$PID_FILE" 2>/dev/null || true)"
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    echo "Planning Poker is running (PID $PID) at http://localhost:$PORT"
    exit 0
  fi
fi

PIDS="$(pgrep -f '(^|/)planning-poker$' 2>/dev/null || true)"
if [ -n "$PIDS" ]; then
  echo "Planning Poker is running (PID $(echo $PIDS | tr ' ' ',')) at http://localhost:$PORT"
  exit 0
fi

echo "Planning Poker is not running."
exit 0
