## Caso real

Un servicio de métricas o de DNS «no recibe nada» y resulta que el cortafuegos o el `docker run -p` solo abrían TCP. Saber si un servicio usa TCP o UDP, y comprobar qué escucha en una máquina, es diagnóstico básico.

## Concepto

| | TCP | UDP |
|---|---|---|
| Conexión | sí (saludo de tres pasos) | no: envía datagramas sueltos |
| Garantías | orden, entrega y reenvío | ninguna: puede perder o desordenar |
| Usos | HTTP, SSH, bases de datos | DNS, vídeo en directo, métricas (StatsD), VPN |

Un puerto TCP 53 y un puerto UDP 53 son cosas distintas: hay que abrir el protocolo correcto en cortafuegos, `docker run -p 53:53/udp` o un Service de Kubernetes (`protocol: UDP`).

`ss` muestra los sockets:

```
ss -tln     # TCP en escucha (estado LISTEN)
ss -uln     # UDP (estado UNCONN: no hay conexiones)
ss -tulnp   # ambos, con el proceso (-p; los de otros usuarios requieren sudo)
```

## Reto

1. Levanta un servicio **TCP** en el puerto 7000.
2. Levanta un servicio **UDP** en el puerto 5353.
3. Compruébalos con `ss`.

## Solución explicada

```
nc -dlk 0.0.0.0 7000 &
nc -dlku 0.0.0.0 5353 &
ss -tuln
```

En la salida, el de 7000 aparece como `tcp LISTEN` y el de 5353 como `udp UNCONN`.

## Errores comunes

- **Olvidar `-u`**: abres TCP en el 5353.
- **Publicar solo TCP en Docker** (`-p 5353:5353`): para UDP hay que escribir `-p 5353:5353/udp`.
- **Buscar UDP con `ss -tln`**: `-t` filtra solo TCP.
- **Esperar un «LISTEN» en UDP**: UDP no tiene conexiones; `ss` lo muestra como `UNCONN`.
