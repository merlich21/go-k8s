#!/usr/bin/env bash
set -euo pipefail
echo "== Versions =="
kubectl version --client --short || true
docker version || echo "no docker"
go version || true
helm version || echo "no helm"
echo "== Cluster =="
kubectl get nodes -o wide
