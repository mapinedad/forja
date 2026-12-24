#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Comandos simples, uno por línea.
set -euo pipefail
docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine
