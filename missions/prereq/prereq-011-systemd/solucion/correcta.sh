#!/usr/bin/env bash
# Solución correcta (solo la ejecuta la CI). Se ejecuta DENTRO del taller como el jugador:
# `forja shell < este-archivo` en modo real y la terminal emulada en modo emulado.
set -euo pipefail
sudo tee /etc/systemd/system/forja-web.service >/dev/null <<'EOF'
[Unit]
Description=Servidor de pruebas de Forja
After=network.target

[Service]
User=forja
ExecStart=/usr/bin/nc -dlk 0.0.0.0 8080
Restart=on-failure

[Install]
WantedBy=multi-user.target
EOF
sudo systemctl enable forja-web.service
