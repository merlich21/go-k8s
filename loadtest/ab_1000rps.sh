#!/usr/bin/env bash
set -euo pipefail
URL="${1:-http://127.0.0.1:8080/ingest}"
echo "Running AB against $URL"
ab -p post.json -T application/json -n 200000 -c 200 "$URL"
