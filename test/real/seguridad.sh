#!/usr/bin/env bash
# Pruebas de seguridad del modo real (modelo de amenazas T6, T7). Solo CI o devcontainer.
set -euo pipefail
FORJA=${FORJA:-$PWD/bin/forja}
export XDG_STATE_HOME=$(mktemp -d) XDG_DATA_HOME=$(mktemp -d)
falla() { echo "::error::$*"; exit 1; }

# T7: un kubeconfig "del usuario" no se modifica.
export HOME_FALSO=$(mktemp -d)
mkdir -p "$HOME_FALSO/.kube"
printf 'apiVersion: v1\nkind: Config\nclusters: []\ncontexts: []\ncurrent-context: produccion\n' > "$HOME_FALSO/.kube/config"
antes=$(sha256sum "$HOME_FALSO/.kube/config" | cut -d' ' -f1)
KUBECONFIG="$HOME_FALSO/.kube/config" "$FORJA" start k8s-010-deployment
despues=$(sha256sum "$HOME_FALSO/.kube/config" | cut -d' ' -f1)
[ "$antes" = "$despues" ] || falla "forja modificó el kubeconfig del usuario"
[ -f "$XDG_STATE_HOME/forja/kubeconfig" ] || falla "no se creó el kubeconfig propio"
echo "✓ T7: kubeconfig del usuario intacto; kubeconfig propio en XDG_STATE_HOME"

# T6: un contenedor ajeno con nombre de misión impide iniciar y nunca se borra.
docker run -d --name forja-web --label propietario=usuario nginx:1.30-alpine >/dev/null
if "$FORJA" start docker-001-primer-contenedor 2>/tmp/err; then falla "start no debió aceptar un forja-web ajeno"; fi
grep -q "Forja no creó" /tmp/err || falla "mensaje de propiedad ausente"
"$FORJA" clean --all --si
docker inspect forja-web >/dev/null || falla "clean borró un contenedor ajeno"
docker rm -f forja-web >/dev/null
echo "✓ T6: un forja-web ajeno bloquea start y sobrevive a clean --all"

# T6: contenedores del usuario sin relación sobreviven a todo el ciclo.
docker run -d --name usuario-db nginx:1.30-alpine >/dev/null
"$FORJA" start docker-001-primer-contenedor
docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine >/dev/null
"$FORJA" check docker-001-primer-contenedor
"$FORJA" clean --all --si
docker inspect usuario-db >/dev/null || falla "clean borró un contenedor del usuario"
if docker inspect forja-web >/dev/null 2>&1; then falla "clean no borró el forja-web creado durante la misión"; fi
docker rm -f usuario-db >/dev/null
echo "✓ T6: clean borra solo lo creado durante la misión"
