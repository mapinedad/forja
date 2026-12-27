## Caso real

Tu carpeta de descargas es un caos: un informe que hay que archivar, una foto, borradores viejos y una carpeta de temporales. Vas a ordenarla sin interfaz gráfica, como harías en un servidor.

## Concepto

| Orden | Qué hace |
|---|---|
| `mkdir carpeta` | crea una carpeta; con `-p` crea también las intermedias y no falla si ya existe |
| `cp origen destino` | copia; el original se queda. Con `-r` copia carpetas enteras |
| `mv origen destino` | mueve o renombra; el original desaparece |
| `rm archivo` | borra archivos; con `-r` borra carpetas con todo su contenido |
| `rmdir carpeta` | borra una carpeta solo si está vacía |

Si el destino de `cp` o `mv` es una carpeta existente, el archivo se coloca dentro con el mismo nombre.

Los **comodines** los expande el shell antes de ejecutar la orden: `*` equivale a cualquier texto y `?` a un carácter. `rm borrador-*.txt` borra `borrador-1.txt` y `borrador-2.txt`.

**En Linux no hay papelera:** lo que borras con `rm` no se recupera. Antes de un `rm` con comodines, prueba el mismo patrón con `ls`.

## Reto

1. Crea `~/trabajo/informes` y `~/trabajo/imagenes`.
2. **Copia** `~/descargas/informe-final.txt` a `~/trabajo/informes/` (el original se queda).
3. **Mueve** `~/descargas/foto.jpg` a `~/trabajo/imagenes/`.
4. **Borra** los dos borradores y la carpeta `~/descargas/tmp` con todo su contenido.

Al terminar, en `~/descargas` solo debe quedar `informe-final.txt`.

## Solución explicada

```
mkdir -p ~/trabajo/informes ~/trabajo/imagenes
cp ~/descargas/informe-final.txt ~/trabajo/informes/
mv ~/descargas/foto.jpg ~/trabajo/imagenes/
ls ~/descargas/borrador-*.txt      # primero comprueba qué borrarías
rm ~/descargas/borrador-*.txt
rm -r ~/descargas/tmp
ls ~/descargas
```

`mkdir` acepta varias carpetas a la vez. El `/` final en el destino deja claro que es una carpeta: si no existiera, `cp` fallaría en lugar de crear un archivo con ese nombre.

## Errores comunes

- **Mover el informe en vez de copiarlo**: el reto pide conservar el original.
- **`rm` sobre una carpeta sin `-r`**: falla con «Is a directory».
- **Copiar a una carpeta que no existe**: `cp informe.txt trabajo/informes` crea un *archivo* llamado `informes` si la carpeta no existe. Por eso conviene `mkdir -p` primero.
- **`rm -rf` con prisa**: un espacio de más (`rm -rf ~/ descargas`) puede borrar tu carpeta personal entera. Revisa antes de pulsar Enter.
