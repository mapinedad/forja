## Caso real

Un contenedor con una fuga de memoria tumba todo el servidor, o un script que se replica sin control agota los procesos de la máquina. Los contenedores no son máquinas virtuales: son procesos normales del kernel con dos mecanismos de aislamiento que conviene entender.

## Concepto

**Namespaces** (espacios de nombres): cada proceso ve una versión aislada de un recurso.

| Namespace | Aísla |
|---|---|
| `pid` | los procesos: dentro, el primero es el PID 1 |
| `net` | interfaces, IP, puertos, rutas |
| `mnt` | puntos de montaje (el sistema de archivos) |
| `uts` | el nombre de máquina |
| `ipc` | memoria compartida y colas |
| `user` | UID y GID (root dentro, sin privilegios fuera) |

Los de cualquier proceso se ven en `/proc/PID/ns/`.

**cgroups** (grupos de control, versión 2): limitan y miden recursos de un grupo de procesos (memoria, CPU, número de procesos, E/S). Viven en `/sys/fs/cgroup`. Si un contenedor supera su memoria, el kernel mata su proceso (*OOM kill*).

Docker los combina: `docker run --memory 64m --cpus 0.5 --pids-limit 50` crea un cgroup con esos límites. Kubernetes hace lo mismo con `resources.limits` de cada contenedor.

Esta misión se juega en tu terminal (Codespaces o local), con Docker, no dentro del taller.

## Reto

Ejecuta un contenedor `forja-limitado` con la imagen `nginx:1.30-alpine`, en segundo plano, limitado a **64 MiB** de memoria, **medio núcleo** de CPU y **50 procesos**.

Después, explora:

```
docker exec forja-limitado ps                          # solo ve sus procesos: namespace pid
docker exec forja-limitado cat /sys/fs/cgroup/memory.max  # 67108864
docker exec forja-limitado cat /sys/fs/cgroup/pids.max    # 50
docker exec forja-limitado hostname                    # namespace uts
```

## Solución explicada

```
docker run -d --name forja-limitado --memory 64m --cpus 0.5 --pids-limit 50 nginx:1.30-alpine
docker inspect --format '{{.HostConfig.Memory}} {{.HostConfig.NanoCpus}} {{.HostConfig.PidsLimit}}' forja-limitado
docker stats --no-stream forja-limitado
```

`docker inspect` muestra los límites en bytes y nanocpus (0,5 CPU = 500000000).

## Errores comunes

- **`--memory 64`** sin unidad: son 64 bytes, y Docker lo rechaza por estar por debajo del mínimo.
- **`--cpus 50`**: pides 50 núcleos, no el 50 %.
- **`--pid=host` u otras opciones `host`**: rompen el aislamiento; el contenedor ve (y puede afectar) al anfitrión.
- **Confundir el límite con la reserva**: `--memory` es un techo; Kubernetes distingue `requests` (reserva) de `limits` (techo).
