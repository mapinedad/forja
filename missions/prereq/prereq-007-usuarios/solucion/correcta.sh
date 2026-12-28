#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
sudo groupadd desarrollo
sudo useradd -m -s /bin/bash -G desarrollo ana
sudo usermod -aG desarrollo forja
