#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta en la terminal del jugador (con Docker).
set -euo pipefail
docker run -d --name forja-limitado --memory 64m --cpus 0.5 --pids-limit 50 nginx:1.30-alpine
