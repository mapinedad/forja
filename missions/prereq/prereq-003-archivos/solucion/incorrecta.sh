#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
mkdir -p ~/trabajo/informes ~/trabajo/imagenes
mv ~/descargas/informe-final.txt ~/trabajo/informes/
mv ~/descargas/foto.jpg ~/trabajo/imagenes/
rm ~/descargas/borrador-*.txt
rm -r ~/descargas/tmp
