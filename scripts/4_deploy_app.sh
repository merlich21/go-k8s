#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/ingress.yaml 
kubectl apply -f k8s/hpa.yaml
kubectl -n go-k8s rollout status deployment/go-k8s-deployment
kubectl -n go-k8s get pods -o wide
kubectl -n go-k8s get hpa
