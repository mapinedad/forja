#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Comandos simples, uno por línea.
set -euo pipefail
kubectl create deployment web --image=nginx:1.30-alpine --replicas=3 -n forja-k8s-010
kubectl rollout status deployment/web -n forja-k8s-010 --timeout=180s
