#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
grep ERROR ~/logs/app.log > ~/errores.txt
grep WARN ~/logs/app.log | wc -l > ~/avisos.txt
