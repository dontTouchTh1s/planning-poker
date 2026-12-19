#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

PORT="${PORT:-8080}"
BIN="./planning-poker"
PID_FILE=".planning-poker.pid"
LOG_FILE=".planning-poker.log"

if [ -f "$PID_FILE" ]; then
  OLD_PID="$(cat "$PID_FILE" 2>/dev/null || true)"
  if [ -n "$OLD_PID" ] && kill -0 "$OLD_PID" 2>/dev/null; then
    echo "Planning Poker is already running (PID $OLD_PID)."
    echo "Open http://localhost:$PORT"
    exit 0
  fi
  rm -f "$PID_FILE"
fi

if lsof -nP -iTCP:"$PORT" -sTCP:LISTEN >/dev/null 2>&1; then
  echo "Port $PORT is already in use:" >&2
  lsof -nP -iTCP:"$PORT" -sTCP:LISTEN >&2
  exit 1
fi

if [ ! -x "$BIN" ]; then
  echo "Building planning-poker..."
  go build -o "$BIN" .
fi

nohup "$BIN" >>"$LOG_FILE" 2>&1 &
PID=$!
echo "$PID" >"$PID_FILE"

for _ in $(seq 1 50); do
  if ! kill -0 "$PID" 2>/dev/null; then
    echo "Planning Poker failed to start. Last log lines:" >&2
    tail -n 20 "$LOG_FILE" >&2 || true
    rm -f "$PID_FILE"
    exit 1
  fi
  if curl -fsS -o /dev/null "http://localhost:$PORT/" 2>/dev/null; then
    echo "Planning Poker started (PID $PID)."
    echo "Open http://localhost:$PORT"
    echo "Logs: $LOG_FILE"
    exit 0
  fi
  sleep 0.1
done

echo "Planning Poker is still starting (PID $PID). Check $LOG_FILE." >&2
