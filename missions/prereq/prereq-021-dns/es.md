## Caso real

«La aplicación no conecta con la base de datos» resulta, muchas veces, ser un problema de nombres: el servidor DNS no conoce el nombre, o alguien dejó una entrada vieja en `/etc/hosts`. Saber cómo se resuelve un nombre te ahorra horas.

## Concepto

El **DNS** traduce nombres (`web.forja.test`) a direcciones IP. Cuando un programa resuelve un nombre en Linux:

1. Mira `/etc/hosts`: entradas locales `IP nombre`.
2. Pregunta al servidor DNS indicado en `/etc/resolv.conf` (líneas `nameserver`).

| Orden | Qué hace |
|---|---|
| `dig nombre` | pregunta directamente al DNS (no mira `/etc/hosts`) |
| `dig +short nombre` | solo la respuesta |
| `nslookup nombre` | alternativa clásica |
| `getent hosts nombre` | resuelve como los programas: `/etc/hosts` y después el DNS |

Los contenedores de una red de Docker se encuentran por nombre gracias a un DNS interno en `127.0.0.11`: así resuelve el taller el servicio `web.forja.test`. Kubernetes hace algo parecido con CoreDNS (`mi-servicio.mi-namespace.svc.cluster.local`).

## Reto

1. Averigua a qué IP apunta `web.forja.test` (solo para explorar).
2. Guarda en `~/dns.txt` la IP del **servidor DNS** que usa el taller.
3. Haz que `api.interno` se resuelva a `10.20.30.40` con una entrada en `/etc/hosts`.

## Solución explicada

```
dig +short web.forja.test           # la IP del servicio
cat /etc/resolv.conf                # nameserver 127.0.0.11
echo 127.0.0.11 > ~/dns.txt
echo "10.20.30.40 api.interno" | sudo tee -a /etc/hosts
getent hosts api.interno            # 10.20.30.40     api.interno
dig +short api.interno              # nada: dig no lee /etc/hosts
```

`sudo tee -a` añade al final de un archivo de root. `sudo echo ... >> /etc/hosts` no funciona: la redirección la hace tu shell, sin privilegios.

## Errores comunes

- **Orden invertido en /etc/hosts** (`api.interno 10.20.30.40`): primero va la IP.
- **`sudo echo ... >> /etc/hosts`**: «Permission denied», porque `>>` no se ejecuta con sudo.
- **Probar con `dig` una entrada de /etc/hosts**: dig solo pregunta al DNS; usa `getent hosts`.
- **Usar `>` con tee sin `-a`**: reemplazarías todo /etc/hosts.
