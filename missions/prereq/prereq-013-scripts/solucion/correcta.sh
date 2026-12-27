#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
cat > ~/organizar.sh <<'EOF'
#!/bin/bash
set -euo pipefail
for f in ~/entrada/*.log; do
  nombre=$(basename "$f")
  anio=${nombre##*-}
  anio=${anio%.log}
  mkdir -p ~/salida/"$anio"
  mv "$f" ~/salida/"$anio"/
  echo "movido $nombre"
done
EOF
chmod u+x ~/organizar.sh
~/organizar.sh
