#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
sudo ip link add br-forja type bridge
sudo ip link set br-forja up
sudo ip addr add 10.99.0.1/24 dev br-forja
sudo ip route add 10.98.0.0/24 dev br-forja
