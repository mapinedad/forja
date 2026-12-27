#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
sed -i 's/^puerto=8000$/puerto=9090/; s/^modo=desarrollo$/modo=produccion/' ~/config/app.conf
