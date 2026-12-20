#!/usr/bin/env bash
set -euo pipefail
kubectl -n monitoring port-forward svc/mon-grafana 3000:80
