## Caso real

Antes de culpar a la aplicación conviene preguntarle directamente al servidor: ¿responde?, ¿con qué código?, ¿qué tipo de contenido envía? `curl` es la herramienta estándar para hacerlo desde la terminal, en tu máquina, en un contenedor o en un pod.

## Concepto

**HTTP** es un protocolo de petición y respuesta en texto:

- La petición lleva un **método** (`GET` leer, `POST` crear, `PUT` reemplazar, `DELETE` borrar, `HEAD` solo cabeceras), una ruta y cabeceras.
- La respuesta lleva un **código de estado**, **cabeceras** (`Content-Type`, `Content-Length`...) y un **cuerpo**.

| Código | Significado |
|---|---|
| 2xx | éxito (200 OK, 201 Created) |
| 3xx | redirección (301, 302) |
| 4xx | error del cliente (400, 401, 403, 404 Not Found, 405 Method Not Allowed) |
| 5xx | error del servidor (500, 502, 503) |

Opciones útiles de `curl`:

| Opción | Efecto |
|---|---|
| `-s` | silencioso (sin barra de progreso) |
| `-o archivo` | guarda el cuerpo en un archivo |
| `-I` | solo cabeceras (HEAD) |
| `-i` | cabeceras y cuerpo |
| `-w '%{http_code}'` | imprime el código de estado |
| `-X MÉTODO` | otro método (`-X POST`) |
| `-f` | falla (código de salida 22) si la respuesta es 4xx o 5xx |

En el taller hay un servidor web (nginx) en `http://web.forja.test`.

## Reto

1. Guarda en `~/estado.json` el cuerpo de `http://web.forja.test/api/estado.json`.
2. Guarda en `~/codigo.txt` **solo** el código de estado de `http://web.forja.test/no-existe`.
3. Guarda en `~/tipo.txt` **solo** la cabecera `Content-Type` de la portada `http://web.forja.test/`.

## Solución explicada

```
curl -s http://web.forja.test/
curl -s -o ~/estado.json http://web.forja.test/api/estado.json
curl -s -o /dev/null -w '%{http_code}' http://web.forja.test/no-existe > ~/codigo.txt
curl -sI http://web.forja.test/ | grep -i '^content-type' > ~/tipo.txt
cat ~/tipo.txt                     # Content-Type: text/html
```

Las cabeceras HTTP terminan en `\r\n` (retorno de carro y salto de línea): por eso, a veces, al mostrarlas aparecen caracteres raros al final.

## Errores comunes

- **Olvidar `-o /dev/null`** al pedir el código: el archivo tendría también la página de error.
- **`-I` sobre una API que no admite HEAD**: algunos servidores responden 405. Prueba `-i` con GET.
- **«Could not resolve host»**: el nombre está mal escrito o el DNS no lo conoce (misión de DNS).
- **Confundir el código de salida de curl con el código HTTP**: un 404 es una respuesta válida para curl (sale con 0) salvo que uses `-f`.
