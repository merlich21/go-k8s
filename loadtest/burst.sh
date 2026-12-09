#!/usr/bin/env bash
set -euo pipefail
URL="${1:-http://127.0.0.1:8080/ingest}"
for i in {1..3000}; do
  if (( i % 100 == 0 )); then
    RPS=2200
  else
    RPS=$((900 + (RANDOM % 250)))
  fi
  curl -s -X POST "$URL" -H 'Content-Type: application/json' -d "{"timestamp":0,"cpu":0.6,"rps":$RPS}" >/dev/null
done
echo "done"
