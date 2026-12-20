#!/usr/bin/env bash
set -euo pipefail
echo "== Versions =="
docker vesion || echo "no docker"
kind version || echo "no kind"
kubectl version --client --short || true
kind create cluster --config=k8s/kind-config.yaml
echo "== Cluster =="
kubectl get nodes -o wide
