#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI): puerto equivocado.
set -euo pipefail
docker run -d --name forja-web -p 8081:80 nginx:1.30-alpine
