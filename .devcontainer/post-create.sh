#!/usr/bin/env bash
# Prepara el Codespace: kind fijado (verificado por la base de sumas de Go) y el binario forja.
set -euo pipefail
go install sigs.k8s.io/kind@v0.33.0
make build
mkdir -p "$HOME/.local/bin"
ln -sf "$PWD/bin/forja" "$HOME/.local/bin/forja"
grep -q 'HOME/.local/bin' "$HOME/.bashrc" || echo 'export PATH="$HOME/.local/bin:$(go env GOPATH)/bin:$PATH"' >> "$HOME/.bashrc"
export PATH="$HOME/.local/bin:$(go env GOPATH)/bin:$PATH"
echo
forja doctor || true
echo
echo "Listo. Empieza con:  forja list   y luego   forja start docker-001-primer-contenedor"
echo "Recuerda: este Codespace consume tu cuota. Al terminar: forja codespace"
