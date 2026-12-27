#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
cat > ~/app/config.yaml <<'EOF'
nombre: tienda
version: "2"
activo: true
puertos:
  - 80
  - 443
base_de_datos:
  host: db.forja.test
  usuario: admin
EOF
