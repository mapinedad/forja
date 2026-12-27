# Qué emula el emulador (y qué no)

El modo emulado corre **entero en tu navegador** (Go compilado a WebAssembly dentro de un Web Worker). **Nunca ejecuta comandos reales**: no tiene acceso a procesos, archivos de tu máquina ni red. La CI lo garantiza: el binario WASM no puede depender de `os/exec` ni de `net` (`make vet`).

La fidelidad se mide contra las herramientas reales. La CI ejecuta las mismas soluciones en Docker, en kind y en el taller real, captura la salida de las sondas (`test/golden/`) y la compara con la del emulador campo a campo (`internal/golden`). En las misiones del taller, las sondas son las **mismas órdenes** en los dos modos (`internal/taller`): en el real las ejecuta `docker exec` y en el emulado el intérprete.

Qué se ignora al comparar: en `taller.procesos`, los procesos de root (el init del contenedor); en `taller.entorno`, las variables del entorno base (`HOME`, `PATH`...; el `PATH` se compara aparte); en `taller.git`, los hashes de commit (dependen de la fecha; los de árbol y blob sí se comparan).

## Terminal (shell)

Desde la fase 2a la terminal es un **intérprete de bash acotado**: el análisis lo hace `mvdan.cc/sh/v3/syntax` (el analizador de shfmt, BSD-3-Clause) y la evaluación es propia (`internal/emu/shell`), sobre un sistema de archivos virtual con directorios, modos, propietarios y comprobación de permisos (`internal/emu/vfs`). Los «programas» son funciones Go: nunca se lanza un proceso.

| Soportado | No soportado (el emulador lo dice) |
|---|---|
| Tuberías, `&&`, `\|\|`, `;`, `!`, subshells `( )`, bloques `{ }` | Sustitución de procesos `<(...)`, `coproc`, `select` |
| Redirecciones `>` `>>` `<` `2>` `2>&1` `&>`, heredocs `<<` `<<-` `<<<` | Descriptores distintos de 0, 1 y 2 |
| Variables, `export`, `local`, `readonly`, `$(...)`, `$((...))`, `${x:-y}`, `${x##*-}`, `${x%.log}`, comodines | Arrays asociativos, `alias` (usa funciones), `trap` |
| `if`, `for` (lista y estilo C), `while`/`until`, `case`, funciones, `return`, `break`, `continue` | Control de trabajos (`fg`, `bg`); `&` solo con órdenes simples |
| `set -e`, `set -u`, `set -o pipefail`, `set -x`; scripts con `#!/bin/bash`, `bash script.sh`, `bash -c`, `bash -lc`, `source` | Intérpretes que no sean shell (`python3`, `perl`...) |
| Orden a medio escribir (comillas, bloques o heredoc sin cerrar): prompt secundario `> ` y Ctrl+C la descarta | |

**Órdenes**: `ls cd pwd mkdir rmdir touch cp mv rm cat less head tail wc grep sort uniq cut tr sed tee diff xargs seq rev find stat chmod chown chgrp basename dirname realpath` · `whoami id groups sudo useradd usermod groupadd userdel getent ps kill pkill pgrep top -b sleep nohup env printenv uname hostname date which` · `apt apt-get dpkg -l tree` (repositorio simulado) · `git` · `jq` · `curl dig nslookup ss nc ip` · `nano` (editor de la web) · `docker` · `kubectl` · `forja`.

- **Sistema**: Debian 13 simulado con el mismo esqueleto que la imagen real (`/etc/passwd`, `/etc/group`, `/etc/profile`, `~/.profile` que lee `~/.bashrc` y añade `~/bin` al PATH). `forja` tiene `sudo` sin contraseña.
- **Procesos**: tabla simulada; `sleep` y `nc -l` lanzados con `&` siguen vivos (los de `sleep N` terminan cuando el reloj simulado avanza N segundos); el resto se ejecuta al momento.
- **Mensajes de error**: los de las coreutils en locale C (inglés), como en el taller real (`LANG=C.UTF-8`). Los propios del emulador llevan `[emulador]`.

## Git (`git ...`)

Subconjunto de Git sobre el sistema de archivos virtual (`internal/emu/git`). **Los hashes de blob y de árbol son los de Git** (SHA-1 sobre el mismo formato de objeto), así que los árboles de un repositorio emulado coinciden con los reales; `TestHashesIgualQueGitReal` lo comprueba contra git, y el golden contra el taller real.

Soportado: `init` (también `--bare`, `-b`), `config` (`--global`, `--list`, `--unset`), `add` (`.`, `-A`, respeta `.gitignore`), `rm` (`--cached`, `-r`), `mv`, `commit` (`-m`, `-a`, `--amend`, `--allow-empty`, `--no-edit`), `status` (largo, `-s`, `--porcelain`, `--ignored`), `log` (`--oneline`, `--format`, `-n`), `show` (`REV` y `REV:ruta`), `diff` (`--staged`, entre commits), `branch` (`-d`, `-D`, `-a`, `--merged`), `switch`, `checkout` (rama, `-b`, `-- archivo`), `restore` (`--staged`), `reset` (`--soft`, `--mixed`, `--hard`), `merge` (avance rápido, tres vías, `--no-ff`, `--abort`), `rebase` (lineal, `--continue`, `--abort`), `remote`, `clone`, `fetch`, `pull` (`--rebase`), `push` (`-u`, `-f`), `tag`, `check-ignore`, `rev-parse`, `symbolic-ref`, `for-each-ref`, `ls-files`.

Diferencias conocidas: la fusión de un archivo modificado en las dos ramas solo es limpia si los cambios no se solapan como bloque (Git fusiona por trozos de forma más fina); los remotos son rutas locales (sin red ni SSH); no hay `stash`, `cherry-pick`, `rebase -i`, packfiles ni compresión zlib (los objetos se guardan sin comprimir en `.git/objects`).

## jq

Subconjunto de jq 1.7 (`internal/emu/jq`) que conserva el orden de las claves y formatea igual que jq (`TestIgualQueJqReal`: 48 filtros comparados con jq real). Filtros, `|`, `,`, `//`, `select`, `map`, `keys`, `has`, `length`, `add`, `sort`/`sort_by`, `group_by`, `unique`, `to_entries`, `join`, `split`, `test`, construcción de arrays y objetos, cortes `[a:b]`, opciones `-r -c -n -e -s`. Sin variables (`as $x`), interpolación `\(...)`, `reduce` ni funciones definidas por el usuario.

## Red

Simulada: el taller (`172.30.0.2`) en la red de Forja con el DNS interno de Docker (`127.0.0.11`) y los servicios del catálogo (`internal/taller/red.go`; hoy, `web.forja.test`, un nginx con archivos estáticos). `curl` (`-s -S -f -I -i -o -O -w -X -L`), `dig` (`+short`), `nslookup`, `getent hosts`, `ss -tulnH`, `nc` (servidor en segundo plano y `-z`), `ip addr` e `ip route`. Las IP emuladas no coinciden con las que asigna Docker: las misiones no validan IP dinámicas.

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

**Comando tras la imagen.** Lo que va después de la imagen en `docker run` es el comando del contenedor (`docker run [OPCIONES] IMAGEN [COMANDO] [ARG...]`). Solo `nginx` y `nginx-debug` (o ningún comando) dejan el contenedor de nginx en ejecución. Con otro comando el contenedor termina al momento, igual que en Docker real:

| Comando | Estado | `docker logs` |
|---|---|---|
| `-p 8080:80 …` (opciones de `docker run` escritas tras la imagen) | `Exited (2)` | `/docker-entrypoint.sh: exec: line 47: illegal option -p` |
| `echo hola` | `Exited (0)` | `hola` |
| `sh`, `ash`, `true` | `Exited (0)` | (vacío) |
| cualquier otro, p. ej. `bash` | `Exited (127)` | `/docker-entrypoint.sh: exec: line 47: bash: not found` |

Los casos `-p`, `echo`, `sh` y `bash` se comparan con Docker real (`test/real/docker-comandos.sh` → `test/golden/docker-comandos/`). Lo demás es una aproximación: el emulador no tiene el sistema de archivos de la imagen. Por ejemplo, `ls` también daría `127`, cuando en Alpine existe.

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

- Línea ≤ 8 KiB; un bloque de varias líneas ≤ 256 KiB.
- ≤ 50 000 órdenes simples por línea (bucles infinitos) y 64 niveles de funciones, scripts o subshells.
- Salida retenida ≤ 1 MiB por comando (buffer circular).
- ≤ 200 contenedores y ≤ 2000 objetos de Kubernetes.
- Historial ≤ 1000 comandos.
- Si el motor no responde en 15 s, la interfaz lo reinicia: se pierde el estado emulado, no el progreso.
