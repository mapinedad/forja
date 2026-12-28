## Caso real

Cada mes llegan decenas de registros con el año en el nombre. Ordenarlos a mano es lento y propenso a errores: un script lo hace en un segundo, siempre igual, y queda documentado.

## Concepto

Un **script** es un archivo con órdenes de shell. Empieza por el *shebang* `#!/bin/bash`, necesita permiso de ejecución y se lanza con `./script.sh` (o su ruta).

Bloques básicos:

```
if [ -f archivo ]; then echo "existe"; else echo "no"; fi
for x in uno dos tres; do echo "$x"; done
while [ "$n" -lt 3 ]; do n=$((n + 1)); done
```

- **Códigos de salida**: cada orden termina con un número; `0` es éxito. `$?` guarda el de la última; `&&` y `||` encadenan según el resultado.
- `set -euo pipefail` al principio hace el script más seguro: se detiene ante el primer error, ante variables sin definir y ante fallos dentro de tuberías.
- **Expansión de parámetros**: `${var##*-}` quita el prefijo más largo hasta `-`; `${var%.log}` quita el sufijo `.log`; `$(orden)` sustituye por la salida de la orden.
- Entrecomilla las variables (`"$f"`) por si contienen espacios.
- Un **heredoc** escribe varias líneas en un archivo: `cat > archivo <<'EOF'` ... `EOF`.

## Reto

1. Escribe `~/organizar.sh`, ejecutable, que mueva cada archivo `.log` de `~/entrada` a `~/salida/AÑO/`, donde AÑO es lo que va entre el último `-` y `.log` (`app-2026.log` → `~/salida/2026/`).
2. Los archivos que no son `.log` se quedan donde están.
3. Ejecútalo.

## Solución explicada

```
cat > ~/organizar.sh <<'EOF'
#!/bin/bash
set -euo pipefail
for f in ~/entrada/*.log; do
  nombre=$(basename "$f")     # app-2026.log
  anio=${nombre##*-}          # 2026.log
  anio=${anio%.log}           # 2026
  mkdir -p ~/salida/"$anio"
  mv "$f" ~/salida/"$anio"/
  echo "movido $nombre"
done
EOF
chmod u+x ~/organizar.sh
~/organizar.sh
```

Las comillas en `<<'EOF'` evitan que el shell expanda `$f` al **escribir** el script: queremos que se expanda al **ejecutarlo**.

## Errores comunes

- **Recorrer `~/entrada/*`**: también movería `notas.txt`, a una carpeta absurda llamada `notas.txt`.
- **Heredoc sin comillas** (`<<EOF`): las variables se sustituyen al crear el archivo y el script queda roto.
- **Variables sin comillas**: un nombre con espacios se partiría en dos argumentos.
- **Sin shebang ni permiso de ejecución**: «Permission denied» o el script lo interpreta otro shell.
