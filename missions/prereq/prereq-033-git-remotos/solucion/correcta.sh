#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
git config --global user.name "Jugadora de Forja"
git config --global user.email jugadora@forja.invalid
cd ~/blog
git pull
mkdir -p articulos
echo "# Aprende Git" > articulos/git.md
git add articulos/git.md
git commit -m "Nuevo artículo sobre Git"
git push
git switch -c borrador
echo "idea: ramas" > ideas.txt
git add ideas.txt
git commit -m "Ideas para el próximo artículo"
git push -u origin borrador
