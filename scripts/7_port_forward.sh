#!/usr/bin/env bash
set -euo pipefail
kubectl -n go-k8s port-forward svc/go-k8s-service 8080:80
