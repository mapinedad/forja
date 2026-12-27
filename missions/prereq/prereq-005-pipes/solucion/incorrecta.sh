#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
grep -i error ~/logs/app.log > ~/errores.txt
grep -c WARN ~/logs/app.log > ~/avisos.txt
