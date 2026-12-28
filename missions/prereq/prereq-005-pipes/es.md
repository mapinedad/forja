## Caso real

Anoche la aplicación falló y el registro tiene cientos de líneas. Tu jefa quiere dos cosas en cinco minutos: las líneas de error y cuántos avisos hubo. Nada de abrir el archivo y copiar a mano.

## Concepto

Cada orden tiene una **entrada estándar** (stdin), una **salida estándar** (stdout) y una **salida de errores** (stderr). El shell te deja conectarlas:

| Sintaxis | Efecto |
|---|---|
| `orden > archivo` | stdout a un archivo (lo reemplaza) |
| `orden >> archivo` | stdout al final del archivo |
| `orden 2> archivo` | stderr a un archivo |
| `orden < archivo` | el archivo como entrada |
| `orden1 \| orden2` | **tubería**: la salida de `orden1` es la entrada de `orden2` |

Herramientas que brillan en tuberías:

- `grep PATRÓN` filtra líneas: `-i` ignora mayúsculas, `-v` invierte, `-c` cuenta, `-n` numera.
- `wc -l` cuenta líneas; `sort` ordena; `uniq -c` cuenta repetidos consecutivos; `head` y `tail` recortan.

Ejemplo: `grep WARN app.log | wc -l` cuenta los avisos.

## Reto

A partir de `~/logs/app.log`:

1. Guarda en `~/errores.txt` **solo** las líneas de nivel `ERROR`, completas y en el orden original.
2. Guarda en `~/avisos.txt` el **número** de líneas de nivel `WARN` (solo el número).

## Solución explicada

```
grep ERROR ~/logs/app.log > ~/errores.txt
grep -c WARN ~/logs/app.log > ~/avisos.txt
# equivalente: grep WARN ~/logs/app.log | wc -l > ~/avisos.txt
```

`grep` distingue mayúsculas: `ERROR` solo coincide con el nivel, no con la palabra «error» que aparece dentro de un mensaje informativo.

## Errores comunes

- **`grep -i error`**: también atrapa «petición completada sin error», que es una línea INFO. Ignorar mayúsculas no siempre ayuda.
- **`wc` sin `-l`**: `wc` a secas imprime líneas, palabras y bytes.
- **`wc -l app.log`** imprime también el nombre del archivo (`3 app.log`). Con tubería o con `grep -c` sale solo el número.
- **`>>` repetido**: si ejecutas dos veces la orden con `>>`, las líneas se duplican.
