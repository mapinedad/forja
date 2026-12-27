#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
mkdir -p ~/bin
printf '#!/bin/bash\necho "Hola, $NOMBRE"\n' > ~/bin/saludo
chmod u+x ~/bin/saludo
echo 'export NOMBRE=Forja' >> ~/.bashrc
