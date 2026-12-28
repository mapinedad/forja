#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
grep nameserver /etc/resolv.conf
echo 127.0.0.11 > ~/dns.txt
echo "10.20.30.40 api.interno" | sudo tee -a /etc/hosts
