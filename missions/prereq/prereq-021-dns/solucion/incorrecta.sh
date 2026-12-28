#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
echo 127.0.0.11 > ~/dns.txt
echo "api.interno 10.20.30.40" | sudo tee -a /etc/hosts
