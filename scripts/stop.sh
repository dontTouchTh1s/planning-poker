#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

PID_FILE=".planning-poker.pid"
PIDS=""

if [ -f "$PID_FILE" ]; then
  PID="$(cat "$PID_FILE" 2>/dev/null || true)"
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    PIDS="$PID"
  fi
  rm -f "$PID_FILE"
fi

if [ -z "$PIDS" ]; then
  PIDS="$(pgrep -f '(^|/)planning-poker$' 2>/dev/null || true)"
fi

if [ -z "$PIDS" ]; then
  echo "Planning Poker is not running."
  exit 0
fi

for PID in $PIDS; do
  kill "$PID" 2>/dev/null || true
done

for _ in $(seq 1 50); do
  STILL_RUNNING=""
  for PID in $PIDS; do
    if kill -0 "$PID" 2>/dev/null; then
      STILL_RUNNING="$STILL_RUNNING $PID"
    fi
  done
  if [ -z "$STILL_RUNNING" ]; then
    echo "Planning Poker stopped."
    exit 0
  fi
  sleep 0.1
done

for PID in $PIDS; do
  kill -9 "$PID" 2>/dev/null || true
done
echo "Planning Poker force-stopped."
