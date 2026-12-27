#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
git config --global user.name "Jugadora de Forja"
git config --global user.email jugadora@forja.invalid
cd ~/api
printf '.env\n*.log\nnode_modules/\nconfig/secretos.env\n' > .gitignore
git rm config/secretos.env
git add .gitignore
git commit -m "Ignora secretos y archivos generados"
