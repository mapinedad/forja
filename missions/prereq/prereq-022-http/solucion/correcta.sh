#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
curl -s -o ~/estado.json http://web.forja.test/api/estado.json
curl -s -o /dev/null -w '%{http_code}' http://web.forja.test/no-existe > ~/codigo.txt
curl -sI http://web.forja.test/ | grep -i '^content-type' > ~/tipo.txt
