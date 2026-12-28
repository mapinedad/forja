## Caso real

Te piden revisar un proyecto que no conoces. Antes de tocar nada necesitas orientarte: qué carpetas hay, dónde está cada cosa y en qué punto del árbol te encuentras.

## Concepto

Linux organiza todo en un **árbol** que empieza en `/` (la raíz). Tu carpeta personal es `/home/forja`, y el shell la abrevia como `~`.

- `pwd` (*print working directory*) muestra la carpeta en la que estás.
- `ls` lista su contenido; `ls -l` añade detalles y `ls -a` muestra también los archivos ocultos (los que empiezan por punto).
- `cd CARPETA` entra en una carpeta; `cd ..` sube un nivel; `cd` solo, o `cd ~`, vuelve a tu carpeta personal; `cd -` vuelve a la anterior.

Las rutas pueden ser:

- **Absolutas**: empiezan por `/` y valen desde cualquier sitio (`/home/forja/proyecto`).
- **Relativas**: se interpretan desde donde estás (`proyecto/docs`, `../logs`).

Truco: pulsa **Tab** para que el shell complete nombres de carpetas y archivos.

## Reto

Dentro de `~/proyecto` hay un archivo llamado `mapa.txt` en alguna subcarpeta.

1. Encuéntralo navegando con `cd` y `ls`.
2. Guarda en `~/respuesta.txt` la **ruta absoluta de la carpeta** que lo contiene (no la del archivo), en una sola línea.

## Solución explicada

```
cd ~/proyecto
ls            # README.md  docs  logs  src
cd src
ls            # app  lib
cd app
ls            # mapa.txt
pwd > ~/respuesta.txt
```

`pwd` imprime la ruta absoluta del directorio actual y `>` la guarda. Usamos `~/respuesta.txt` (ruta absoluta abreviada) para que el archivo quede en tu carpeta personal aunque estés en otra parte.

También servía `find ~/proyecto -name mapa.txt`, que busca por nombre en todo el árbol.

## Errores comunes

- **Guardar la ruta del archivo** (`.../app/mapa.txt`) en vez de la de la carpeta.
- **Escribir `> respuesta.txt` sin `~/`**: el archivo se crea en la carpeta actual, no en la personal.
- **Escribir la ruta a mano** con una errata. Deja que `pwd` la escriba por ti.
- Confundir `cd ..` (subir) con `cd .` (quedarse donde estás).
