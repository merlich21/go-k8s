#!/usr/bin/env bash
set -euo pipefail
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm repo update

# kubectl create namespace ingress-nginx

# helm install nginx-ingress ingress-nginx/ingress-nginx --namespace ingress-nginx --create-namespace

# kubectl get pods -n ingress-nginx
# kubectl get svc -n ingress-nginx

kubectl apply -f https://raw.githubusercontent.com/projectcontour/contour/v1.33.7/examples/render/contour.yaml
kubectl get pods -n projectcontour

kubectl apply -f k8s/ingress.yaml


