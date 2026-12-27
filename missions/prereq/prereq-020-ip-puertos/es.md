## Caso real

Arrancas un servicio en un servidor y desde fuera nadie puede conectarse; o al revés: una base de datos de pruebas queda abierta a toda la red. Las dos cosas dependen de lo mismo: en qué **dirección** y en qué **puerto** escucha el programa.

## Concepto

- Una **dirección IP** identifica una interfaz de red. IPv4 tiene cuatro números de 0 a 255 (`172.30.0.2`). `ip addr` (o `hostname -I`) muestra las del taller.
- **127.0.0.1** (`localhost`) es la interfaz de *loopback*: solo existe dentro de la propia máquina.
- Un **puerto** (1–65535) distingue programas en la misma IP: 22 para SSH, 80 para HTTP, 443 para HTTPS, 5432 para PostgreSQL...
- Un servidor **escucha** en `IP:puerto`. `0.0.0.0` significa «en todas las interfaces». Si escucha en `127.0.0.1`, solo lo alcanzan los programas de la misma máquina.
- `ss -tln` lista los sockets TCP en escucha (`-t` TCP, `-l` en escucha, `-n` números en vez de nombres).

`nc` (netcat) es la navaja suiza de la red. En el taller usamos la versión de OpenBSD:

```
nc -dlk 0.0.0.0 8000 &
```

`-l` escucha, `-k` sigue escuchando tras cada conexión y `-d` no lee del teclado; el `&` lo deja en segundo plano.

En Docker y Kubernetes verás este problema a menudo: un proceso que escucha en `127.0.0.1` dentro de un contenedor no es accesible desde fuera aunque publiques el puerto.

## Reto

En el taller:

1. Arranca un servidor TCP en el puerto **8000** accesible desde **todas** las interfaces.
2. Arranca otro en el puerto **9000** accesible **solo desde localhost**.

En modo real, valida sin cerrar la terminal del taller (o lánzalos con `nohup`).

## Solución explicada

```
ip addr                        # la IP del taller en eth0 y 127.0.0.1 en lo
nc -dlk 0.0.0.0 8000 &
nc -dlk 127.0.0.1 9000 &
ss -tln                        # 0.0.0.0:8000 y 127.0.0.1:9000 en LISTEN
nc -z 127.0.0.1 9000 && echo "9000 responde"
```

`nc -z` comprueba si un puerto acepta conexiones sin enviar datos.

## Errores comunes

- **`nc -lk 8000`**: en la versión de OpenBSD, en modo escucha el primer argumento es la dirección; con uno solo, `8000` se toma como dirección y falta el puerto.
- **Puertos por debajo de 1024** (`nc -l 0.0.0.0 80`): solo root puede usarlos.
- **Puerto ocupado**: «Address already in use». Busca quién lo usa con `ss -tlnp`.
- **Cerrar la terminal** (modo real): los procesos en segundo plano reciben HUP y terminan.
