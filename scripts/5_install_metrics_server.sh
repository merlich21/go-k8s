#!/usr/bin/env bash
set -euo pipefail
# if kubectl -n kube-system get deploy metrics-server >/dev/null 2>&1; then
#   echo "metrics-server already present"
# else
#   kubectl apply -f https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml
# fi
# echo "Waiting for metrics-server..."
# kubectl -n kube-system rollout status deployment/metrics-server || true
# echo "If 'kubectl top' fails, edit metrics-server to add: --kubelet-insecure-tls"
kubectl apply -f k8s/metrics_server/components.yaml
kubectl get pods -n kube-system
kubectl top nodes || true

