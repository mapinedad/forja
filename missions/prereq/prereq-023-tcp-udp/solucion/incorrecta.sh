#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
nc -dlk 0.0.0.0 7000 &
nc -dlk 0.0.0.0 5353 &
