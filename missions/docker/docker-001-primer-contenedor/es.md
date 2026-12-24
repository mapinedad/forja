## Caso real

Tu equipo necesita una página de mantenimiento **ya**. No hay tiempo de instalar y configurar un servidor web en la máquina: alguien propone "levántalo en un contenedor". En dos minutos la página está arriba, y si algo sale mal basta con borrar el contenedor: tu sistema queda intacto.

## Concepto

Un **contenedor** es un proceso aislado que arranca a partir de una **imagen**: un paquete inmutable con el programa y todo lo que necesita. `docker run` hace tres cosas a la vez: descarga la imagen si no la tienes, crea el contenedor y lo arranca.

Por defecto, la red de un contenedor está aislada de tu máquina. Para que algo de afuera pueda llegar a él hay que **publicar un puerto**: `-p 8080:80` significa "lo que llegue al puerto 8080 de mi máquina, envíalo al puerto 80 del contenedor".

Comandos útiles:

- `docker ps` lista los contenedores en ejecución (`docker ps -a` incluye los detenidos).
- `docker stop NOMBRE` detiene un contenedor; `docker rm NOMBRE` lo elimina.
- `docker logs NOMBRE` muestra lo que el proceso escribió en su salida.

## Reto

Ejecuta un contenedor que cumpla **todo** esto:

1. Se llama `forja-web`.
2. Usa la imagen `nginx:1.30-alpine`.
3. Está **en ejecución**, en segundo plano.
4. El puerto **80** del contenedor está publicado en el puerto **8080** de tu máquina.

Cuando creas que está listo, valida con el botón **Validar** (o `forja check` en modo real).

## Solución explicada

```
docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine
```

- `-d` (*detached*) deja el contenedor corriendo en segundo plano y te devuelve la terminal.
- `--name forja-web` le da un nombre fijo; sin él, Docker inventa uno aleatorio y la validación no podría encontrarlo.
- `-p 8080:80` publica el puerto: primero va el de **tu máquina**, luego el del **contenedor**.
- `nginx:1.30-alpine` es `repositorio:etiqueta`. Fijar la etiqueta evita que mañana obtengas otra versión distinta sin darte cuenta.

El juego no mira qué escribiste: mira el **estado** del contenedor (`docker inspect forja-web`). Por eso también valdría crear el contenedor con `docker create` y arrancarlo después con `docker start`.

## Errores comunes

- **Invertir los puertos** (`-p 80:8080`): publicas el 80 de tu máquina hacia un puerto donde nginx no escucha.
- **Olvidar `-d`**: el contenedor corre en primer plano y ocupa tu terminal; si lo cortas con Ctrl+C, se detiene.
- **Nombre en uso**: si ya existe un contenedor `forja-web` (aunque esté detenido), `docker run` falla. Bórralo con `docker rm -f forja-web` y vuelve a intentarlo.
- **Puerto 8080 ocupado** en tu máquina (modo local): otro programa ya lo usa. Detén ese programa; esta misión exige el 8080.
