#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
cd ~/app
git restore app.conf
echo "Ajusta el timeout para las pruebas" > ~/culpable.txt
