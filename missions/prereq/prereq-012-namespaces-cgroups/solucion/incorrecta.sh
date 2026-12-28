#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta en la terminal del jugador (con Docker).
set -euo pipefail
docker run -d --name forja-limitado --memory 64m --cpus 0.5 nginx:1.30-alpine
