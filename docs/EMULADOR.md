# Qué emula el emulador (y qué no)

El modo emulado corre **entero en tu navegador** (Go compilado a WebAssembly dentro de un Web Worker). **Nunca ejecuta comandos reales**: no tiene acceso a procesos, archivos de tu máquina ni red. La CI lo garantiza: el binario WASM no puede depender de `os/exec` ni de `net` (`make vet`).

La fidelidad se mide contra las herramientas reales. La CI ejecuta las mismas soluciones en Docker y en kind, captura la salida (`test/golden/`) y la compara con la del emulador campo a campo (`internal/golden`).

## Terminal (shell)

| Soportado | No soportado (el emulador lo dice explícitamente) |
|---|---|
| Comillas simples y dobles, `\` como escape, comentarios `#` | Tuberías `\|`, redirecciones `>` `<`, encadenamiento `;` `&&` `&` |
| `help`, `clear`, `history`, `echo`, `pwd`, `ls`, `cat`, `rm` | Variables `$X`, sustitución `$(...)` y backticks |
| `nano`/`vim`/`editar ARCHIVO`: abre un editor (archivos en `/home/forja`, máx. 256 KiB c/u, 8 MiB total) | Directorios reales, permisos, procesos |
| `forja list \| show \| start \| check \| hint \| reset \| progreso` | |

## Docker (`docker ...`)

| Comando | Soportado |
|---|---|
| `run` / `create` | `-d`, `--name`, `-p [IP:]HOST:CONT[/tcp\|udp]`, `-e`, `--rm`, `-l`, `-i`, `-t`. Sin `-d` simula que pulsaste Ctrl+C (el contenedor queda detenido) |
| `start`, `stop`, `rm [-f]` | Sí, con los errores reales más comunes: nombre en uso, puerto ocupado, borrar un contenedor en ejecución |
| `ps [-a] [-q]`, `container ls` | Sí |
| `logs [-f]` | Salida representativa de la imagen; `-f` no se sigue en vivo |
| `inspect` | JSON; sin `--format` |
| `images`, `pull` | Solo con las imágenes de las misiones (registro emulado sin red) |

Mensajes de error: reproducen los de Docker 28 en lo esencial, pero pueden diferir en detalles.

**Comparado con la salida real (golden)** en `docker container inspect`: `Name`, `State.Status`, `State.Running`, `State.ExitCode`, `Config.Image`, `Config.Cmd`, `Config.Entrypoint`, `Config.ExposedPorts`, `Config.StopSignal`, `HostConfig.PortBindings`, `HostConfig.RestartPolicy.Name`, `HostConfig.AutoRemove`.

**No se emula:** redes definidas por el usuario, volúmenes, `exec`, `build` (llega en la fase 3), límites de recursos, Compose (fase 3). `NetworkSettings` depende del host y no se compara.

## Kubernetes (`kubectl ...`)

Un API server en memoria de un nodo (`forja-control-plane`, v1.37.0) con controladores simplificados de Deployment y ReplicaSet y un reloj discreto: cada comando avanza 1 s simulado y los Pods tardan 2 s en estar listos.

| Comando | Soportado |
|---|---|
| `get` | `deployments`, `replicasets`, `pods`, `namespaces`, `nodes`; `NOMBRE`, `-n`, `-A`, `-l clave=valor`, `-o json\|yaml\|wide\|name` |
| `create` | `deployment NOMBRE --image=... [--replicas=N] [--port=P]`, `namespace NOMBRE` |
| `apply -f ARCHIVO` | `v1/Namespace` y `apps/v1/Deployment` con un contenedor (`name`, `image`, `ports`, `imagePullPolicy`). **Cualquier otro campo se rechaza** con un mensaje explícito, en vez de ignorarlo |
| `scale`, `delete` | `deployment`, `pod` (también con `-l`), `namespace` |
| `rollout status deployment/NOMBRE` | Sí, con `--timeout` y *progress deadline* (600 s simulados) |
| `describe deployment` | Versión simplificada, sin eventos |
| `config current-context`, `version` | Sí |

**Comparado con la salida real (golden):** el objeto Deployment completo de `kubectl get deployment -o json`, salvo `uid`, `resourceVersion`, `creationTimestamp`, las marcas de tiempo de las condiciones y el hash del ReplicaSet en los mensajes (el algoritmo exacto del `pod-template-hash` no se reproduce).

**No se emula (todavía):** Services, Ingress, ConfigMaps, Secrets, sondas, recursos, scheduling, RBAC y el resto de la ruta de Kubernetes (llegan en la fase 4). Tampoco la estrategia *rolling update* fina: al cambiar la plantilla, el ReplicaSet antiguo pasa a 0 de inmediato. Ni eventos, ni `--watch`, ni `--dry-run`.

## Límites (modelo de amenazas T8)

- Línea ≤ 8 KiB.
- Salida retenida ≤ 1 MiB por comando (buffer circular).
- ≤ 200 contenedores y ≤ 2000 objetos de Kubernetes.
- Historial ≤ 1000 comandos.
- Si el motor no responde en 15 s, la interfaz lo reinicia: se pierde el estado emulado, no el progreso.
