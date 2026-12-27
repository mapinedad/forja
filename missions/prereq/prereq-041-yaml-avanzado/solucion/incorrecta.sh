#!/usr/bin/env bash
# Solución incorrecta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
cat > ~/despliegue.yaml <<'EOF'
tipo: config
script: >
  #!/bin/sh
  echo hola
  echo adios
---
tipo: entornos
base: &base
  replicas: 2
  imagen: nginx:1.30-alpine
pruebas: *base
produccion:
  <<: *base
  replicas: 5
EOF
