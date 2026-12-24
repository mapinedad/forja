#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI): 2 réplicas en lugar de 3.
set -euo pipefail
kubectl create deployment web --image=nginx:1.30-alpine --replicas=2 -n forja-k8s-010
kubectl rollout status deployment/web -n forja-k8s-010 --timeout=180s
