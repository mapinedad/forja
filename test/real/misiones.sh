#!/usr/bin/env bash
# Criterio de aceptación en modo real: para cada misión con modo local, la solución correcta
# pasa y la incorrecta falla. Captura además las salidas reales (golden) de cada sonda.
# Uso: test/real/misiones.sh DIR_GOLDEN      (solo CI o devcontainer: crea y borra recursos)
set -euo pipefail
DIR_GOLDEN=${1:?uso: misiones.sh DIR_GOLDEN}
FORJA=${FORJA:-$PWD/bin/forja}
export XDG_STATE_HOME=${XDG_STATE_HOME:-$(mktemp -d)} XDG_DATA_HOME=${XDG_DATA_HOME:-$(mktemp -d)}
mkdir -p "$DIR_GOLDEN"
fallos=0

esperar_codigo() { # esperar_codigo CODIGO_ESPERADO comando...
  local quiero=$1; shift
  set +e; "$@"; local rc=$?; set -e
  if [ "$rc" -ne "$quiero" ]; then echo "::error::$* terminó con $rc (se esperaba $quiero)"; fallos=$((fallos+1)); fi
}

for yaml in missions/*/*/mision.yaml; do
  dir=$(dirname "$yaml"); id=$(basename "$dir")
  if ! grep -Eq '^modos:.*\blocal\b' "$yaml"; then continue; fi
  for caso in correcta incorrecta; do
    echo "::group::$id / $caso"
    "$FORJA" start "$id"
    eval "$("$FORJA" env)"
    if grep -Eq '^\s+taller: true' "$yaml"; then
      # Misiones del taller: la solución se ejecuta dentro del contenedor, como el jugador.
      "$FORJA" shell < "$dir/solucion/$caso.sh"
    else
      bash "$dir/solucion/$caso.sh"
    fi
    if [ "$caso" = correcta ]; then
      "$FORJA" captura "$id" "$DIR_GOLDEN/$id"
      # Medición para declarar requisitos reales de cada misión (CPU/RAM del nodo kind o del contenedor).
      docker stats --no-stream --format 'MEDICION {{.Name}} cpu={{.CPUPerc}} mem={{.MemUsage}}' $(docker ps -q) || true
      esperar_codigo 0 "$FORJA" check "$id"
    else
      esperar_codigo 1 "$FORJA" check "$id"
    fi
    "$FORJA" reset "$id" --si
    echo "::endgroup::"
  done
  "$FORJA" clean --si
done
"$FORJA" clean --all --si
if [ "$fallos" -ne 0 ]; then echo "$fallos comprobación(es) fallaron"; exit 1; fi
echo "Todas las misiones reales: correcta pasa, incorrecta falla."
