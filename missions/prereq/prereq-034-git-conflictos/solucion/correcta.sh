#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
git config --global user.name "Jugadora de Forja"
git config --global user.email jugadora@forja.invalid
cd ~/config
git merge colega || true
printf 'puerto=8443\nmax_conexiones=100\nregistro=info\n' > servidor.conf
git add servidor.conf
git commit --no-edit
git switch docs
git rebase main
git switch main
git merge docs
