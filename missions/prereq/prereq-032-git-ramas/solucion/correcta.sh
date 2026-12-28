#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
git config --global user.name "Jugadora de Forja"
git config --global user.email jugadora@forja.invalid
cd ~/tienda
git switch -c descuentos
echo "NAVIDAD: 10%" > descuentos.txt
git add descuentos.txt
git commit -m "Añade los descuentos"
git switch main
git merge descuentos
git branch -d descuentos
