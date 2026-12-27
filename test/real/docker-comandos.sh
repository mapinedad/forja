#!/usr/bin/env bash
# Captura cómo termina un contenedor de nginx:1.30-alpine cuando se le pasa otro comando
# (todo lo que va después de la imagen en docker run). El emulador reproduce estos casos;
# internal/emu lo compara con test/golden/docker-comandos/. Solo CI o devcontainer.
set -euo pipefail
destino=${1:?uso: docker-comandos.sh DIR_GOLDEN}/docker-comandos
mkdir -p "$destino"
imagen=nginx:1.30-alpine

caso() {
	local clave=$1; shift
	local nombre=forja-cmd-$clave
	docker rm -f "$nombre" >/dev/null 2>&1 || true
	docker run -d --name "$nombre" "$imagen" "$@" >/dev/null
	timeout 30 docker wait "$nombre" >/dev/null || { echo "::error::$nombre sigue en ejecución"; docker rm -f "$nombre" >/dev/null; exit 1; }
	jq -n \
		--argjson args "$(printf '%s\n' "$@" | jq -R . | jq -s .)" \
		--argjson estado "$(docker container inspect "$nombre" --format '{{json .State}}')" \
		--arg logs "$(docker logs "$nombre" 2>&1)" \
		'{args: $args, status: $estado.Status, exit_code: $estado.ExitCode, logs: $logs}' >"$destino/$clave.json"
	docker rm -f "$nombre" >/dev/null
	echo "✓ capturado $clave: $(jq -c '{exit_code, logs}' "$destino/$clave.json")"
}

# El error del jugador: opciones de docker run escritas después de la imagen.
caso opciones-tras-imagen -p 8080:80 --name forja-web
caso echo echo hola
caso sh sh
caso inexistente bash
