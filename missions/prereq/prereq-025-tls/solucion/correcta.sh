#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
mkdir -p ~/tls
openssl req -x509 -newkey rsa:2048 -nodes -keyout ~/tls/forja.key -out ~/tls/forja.crt -days 30 -subj "/CN=forja.test" -addext "subjectAltName=DNS:forja.test,DNS:www.forja.test"
chmod 600 ~/tls/forja.key
