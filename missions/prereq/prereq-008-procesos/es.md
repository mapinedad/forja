## Caso real

Un servidor va lento. Sospechas de un proceso que se quedó colgado. Tienes que verlo, identificarlo y terminarlo sin tocar el servicio que sí debe seguir funcionando.

## Concepto

Un **proceso** es un programa en ejecución. Cada uno tiene un **PID** (identificador), un usuario y un estado (`S` durmiendo, `R` ejecutándose, `Z` zombi...).

- `ps` muestra tus procesos de esta terminal; `ps -ef` o `ps aux` muestran todos.
- `pgrep NOMBRE` devuelve PID; `pgrep -a` añade la línea de órdenes y `-f` busca en ella completa.
- `top` los muestra en vivo (en el taller real; `q` para salir).

Una orden con `&` al final se queda en **segundo plano**. `jobs` lista los de tu terminal y `$!` guarda el PID del último lanzado.

Para terminar un proceso se le envía una **señal**:

| Orden | Señal | Efecto |
|---|---|---|
| `kill PID` | TERM (15) | le pide que termine ordenadamente |
| `kill -9 PID` | KILL (9) | lo mata sin opción a limpiar: último recurso |
| `pkill -f PATRÓN` | TERM | igual, buscando por la línea de órdenes |

Al cerrar la terminal, el shell envía la señal HUP a sus trabajos en segundo plano. Para que un proceso sobreviva, lánzalo con `nohup orden &`.

## Reto

1. Lanza en segundo plano `sleep 900` (el «servicio» que debe seguir vivo).
2. Lanza en segundo plano `sleep 901` (el proceso «colgado»).
3. Encuentra `sleep 901` y termínalo sin tocar `sleep 900`.

En modo real, valida **sin cerrar** la terminal del taller: abre otra terminal para `forja check`, o lanza los procesos con `nohup`.

## Solución explicada

```
sleep 900 &
sleep 901 &
pgrep -a sleep          # muestra los PID de ambos
kill 1234               # el PID de "sleep 901" que te haya salido
# o, sin buscar el PID: pkill -f 'sleep 901'
ps -ef | grep sleep
```

`pkill sleep` mataría los dos: por eso `-f` con la orden completa.

## Errores comunes

- **`kill -9` como primera opción**: el proceso no puede cerrar archivos ni liberar recursos. Prueba antes `kill` a secas.
- **Matar por nombre corto** (`pkill sleep`): termina todos los `sleep`, incluido el servicio.
- **Equivocarse de PID**: copia el número de `pgrep` o `ps`; no lo adivines.
- **Cerrar la terminal antes de validar** (modo real): los procesos lanzados con `&` reciben HUP y terminan.
