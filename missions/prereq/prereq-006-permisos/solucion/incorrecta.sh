#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
chmod 644 ~/secretos/clave.txt
chmod u+x ~/scripts/respaldo.sh
sudo chown forja:forja /srv/compartido
