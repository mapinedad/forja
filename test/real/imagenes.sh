#!/usr/bin/env bash
# Verifica que cada etiqueta de missions/policy/imagenes.yaml siga resolviendo al digest fijado.
set -euo pipefail
estado=0
while read -r ref digest; do
  actual=$(docker buildx imagetools inspect "$ref" --format '{{json .Manifest.Digest}}' | tr -d '"')
  if [ "$actual" = "$digest" ]; then echo "✓ $ref → $digest"; else echo "::warning::$ref ahora resuelve a $actual (fijado: $digest). Revisa y actualiza la política y las misiones."; estado=1; fi
done < <(awk '/- ref:/{r=$3} /digest:/{print r, $2}' missions/policy/imagenes.yaml)
# Base del taller (images/taller/Dockerfile): se informa el digest actual para fijarlo o detectar deriva.
for ref in debian:trixie-slim; do
  echo "::notice::$ref resuelve a $(docker buildx imagetools inspect "$ref" --format '{{json .Manifest.Digest}}' | tr -d '"')"
done
exit $estado
