#!/usr/bin/env bash
set -euo pipefail
kubectl create ns monitoring 2>/dev/null || true
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm install mon prometheus-community/kube-prometheus-stack  -n monitoring
kubectl -n monitoring get pods
kubectl apply -f k8s/mon/servicemonitor.yaml
kubectl apply -f k8s/mon/prometheus-rule.yaml
