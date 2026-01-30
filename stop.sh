#!/bin/bash

set -e

port=8080
pids=""

if command -v lsof >/dev/null 2>&1; then
  pids=$(lsof -ti tcp:$port || true)
elif command -v fuser >/dev/null 2>&1; then
  pids=$(fuser -n tcp $port 2>/dev/null || true)
else
  echo "No lsof or fuser found; cannot detect server process on port $port."
  exit 1
fi

if [ -z "$pids" ]; then
  echo "No server process found on port $port."
  exit 0
fi

echo "Stopping server process(es) on port $port: $pids"
kill -TERM $pids 2>/dev/null || true
sleep 1

still_running=""
for pid in $pids; do
  if kill -0 "$pid" 2>/dev/null; then
    still_running="$still_running $pid"
  fi
done

if [ -n "$still_running" ]; then
  echo "Force stopping remaining process(es):$still_running"
  kill -KILL $still_running 2>/dev/null || true
fi

echo "Server stopped."
