#!/usr/bin/env bash
set -euo pipefail
kubectl create ns go-k8s 2>/dev/null || true
# helm repo add bitnami oci://registry-1.docker.io/bitnamicharts/
# helm repo update
# helm upgrade --install redis bitnami/redis -n go-k8s   --set architecture=standalone   --set auth.enabled=false
helm install my-release oci://registry-1.docker.io/bitnamicharts/redis
kubectl -n go-k8s get pods -o wide
kubectl -n go-k8s get svc
