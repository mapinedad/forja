## Caso real

Un servicio arrancado a mano con `nohup` muere en el siguiente reinicio o al primer fallo, y nadie se entera. En Linux eso lo resuelve **systemd**: arranca los servicios al iniciar el sistema, los reinicia si fallan y guarda sus registros. Los nodos de Kubernetes ejecutan así `kubelet` y el runtime de contenedores (la primera parada cuando un nodo está NotReady en el examen CKA).

## Concepto

Una **unidad de servicio** es un archivo INI:

```
[Unit]
Description=Qué es
After=network.target          # orden de arranque

[Service]
User=usuario                  # nunca root si no hace falta
ExecStart=/ruta/absoluta args # el proceso principal
Restart=on-failure            # reiniciar si termina con error

[Install]
WantedBy=multi-user.target    # «arráncame en el arranque normal»
```

| Orden | Qué hace |
|---|---|
| `sudo systemctl daemon-reload` | relee las unidades tras editarlas |
| `sudo systemctl enable NOMBRE` | lo arranca en cada inicio (crea un enlace en `multi-user.target.wants/`) |
| `sudo systemctl start` / `stop` / `restart NOMBRE` | lo arranca, para o reinicia ahora |
| `systemctl status NOMBRE` | estado, PID y últimas líneas del registro |
| `journalctl -u NOMBRE -f` | registros del servicio, en vivo |
| `systemd-analyze verify archivo` | comprueba la sintaxis de una unidad |

**Limitación del taller:** el taller es un contenedor y su proceso 1 no es systemd, así que `start`, `status` y `journalctl` no funcionan dentro de él («System has not been booted with systemd»). Sí funcionan escribir la unidad, verificarla y habilitarla, que es lo que valida esta misión. Para practicar `start`, `status` y `journalctl`, usa una máquina virtual o un servidor Linux de pruebas.

## Reto

1. Crea `/etc/systemd/system/forja-web.service` que ejecute `/usr/bin/nc -dlk 0.0.0.0 8080` como el usuario `forja`, se reinicie si falla y se instale en `multi-user.target`.
2. Habilítalo para que arranque con el sistema.

## Solución explicada

```
sudo tee /etc/systemd/system/forja-web.service <<'EOF'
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
systemd-analyze verify /etc/systemd/system/forja-web.service
sudo systemctl enable forja-web.service
ls -l /etc/systemd/system/multi-user.target.wants/
```

En un servidor con systemd seguirías con `sudo systemctl daemon-reload`, `sudo systemctl start forja-web`, `systemctl status forja-web` y `journalctl -u forja-web`.

## Errores comunes

- **Ruta relativa en `ExecStart`** (`nc -dlk ...`): systemd exige ruta absoluta.
- **Olvidar `[Install]`**: `systemctl enable` responde que la unidad no tiene configuración de instalación.
- **Editar la unidad y no hacer `daemon-reload`** (en un sistema real): systemd sigue usando la versión anterior.
- **Ejecutar como root** un servicio que no lo necesita: usa `User=`.
