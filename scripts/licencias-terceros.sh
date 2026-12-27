#!/usr/bin/env bash
# Genera el aviso de licencias de terceros que se distribuye con el sitio web: módulos Go
# enlazados en el WASM y paquetes npm de producción. Uso: scripts/licencias-terceros.sh > archivo
set -euo pipefail
echo "Forja incluye software de terceros. Sus licencias se reproducen a continuación."
GOOS=js GOARCH=wasm go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/forja-wasm | sort -u |
while read -r mod ver dir; do
  echo; echo "================================================================"; echo "$mod $ver"; echo "================================================================"
  for f in "$dir"/LICENSE* "$dir"/COPYING*; do if [ -f "$f" ]; then cat "$f"; fi; done
done
for dep in $(node -e 'console.log(Object.keys(require("./web/package.json").dependencies||{}).join(" "))'); do
  d="web/node_modules/$dep"
  echo; echo "================================================================"; echo "$dep $(node -p "require('./$d/package.json').version")"; echo "================================================================"
  cat "$d"/LICENSE* 2>/dev/null || true
done
