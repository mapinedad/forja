## Caso real

La aplicación del equipo arranca en el puerto equivocado y en modo de desarrollo. La configuración vive en un archivo de texto en el servidor: hay que leerlo y corregir dos líneas sin estropear las demás.

## Concepto

Para **leer** archivos de texto:

- `cat archivo` lo vuelca entero en la pantalla (ideal para archivos cortos).
- `less archivo` lo muestra por páginas: flechas o espacio para avanzar, `/texto` para buscar, `q` para salir.
- `head` y `tail` muestran el principio y el final (`tail -n 20 archivo`).

Para **editar**, `nano` es el editor más sencillo de la terminal:

| Tecla | Acción |
|---|---|
| flechas | moverse |
| Ctrl+O, Enter | guardar |
| Ctrl+X | salir |
| Ctrl+W | buscar |
| Ctrl+K | cortar la línea |

En scripts se usa `sed`, que edita sin abrir nada: `sed -i 's/viejo/nuevo/' archivo` sustituye la primera aparición de `viejo` en cada línea (`-i` guarda el cambio en el propio archivo).

Los archivos de configuración suelen tener una opción `clave=valor` por línea, y las líneas que empiezan por `#` son comentarios.

## Reto

En `~/config/app.conf`:

1. Cambia el puerto a **9090**: la línea debe quedar `puerto=9090`.
2. Cambia el modo a **produccion** (sin tilde): `modo=produccion`.
3. Deja el resto de líneas como estaban.

## Solución explicada

Con nano:

```
nano ~/config/app.conf
# cambia 8000 por 9090 y desarrollo por produccion; Ctrl+O, Enter, Ctrl+X
cat ~/config/app.conf
```

Con sed, en una sola orden (lo que usarías en un script):

```
sed -i 's/^puerto=8000$/puerto=9090/; s/^modo=desarrollo$/modo=produccion/' ~/config/app.conf
```

`^` y `$` anclan el patrón al principio y al final de la línea, así `sed` no toca otra línea que contenga «8000» por casualidad. El `;` separa dos sustituciones.

## Errores comunes

- **Añadir espacios** (`puerto = 9090`): muchos programas no lo aceptan y el reto exige el formato exacto.
- **Duplicar la línea** en lugar de cambiarla: si queda `puerto=8000` además de `puerto=9090`, ¿cuál usa la aplicación?
- **Salir de nano sin guardar**: Ctrl+X pregunta si guardar los cambios; responde `Y` (o `S`).
- **Olvidar `-i` en sed**: sin él, sed muestra el resultado en pantalla pero no modifica el archivo.
