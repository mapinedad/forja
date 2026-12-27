#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
cd ~
jq -r '.servicios[] | select(.activo) | .nombre' datos/servicios.json > activos.txt
jq '[.servicios[] | select(.equipo == "backend") | .puerto]' datos/servicios.json > backend.json
