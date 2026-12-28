#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
git config --global user.name "Jugadora de Forja"
git config --global user.email jugadora@forja.invalid
cd ~/app
git commit -q -am "Activa la depuración"
echo "Ajusta el timeout para las pruebas" > ~/culpable.txt
