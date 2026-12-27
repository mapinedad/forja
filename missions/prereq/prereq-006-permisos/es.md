## Caso real

Un compañero dejó un token de acceso legible por cualquiera, un script de respaldo que no se puede ejecutar y una carpeta del servidor que solo puede usar root. Tres problemas de permisos, tres órdenes.

## Concepto

`ls -l` muestra los permisos al principio de cada línea:

```
-rw-r--r-- 1 forja forja 16 Dec  1 10:00 clave.txt
drwxr-xr-x 2 root  root  4096 Dec  1 10:00 compartido
```

El primer carácter es el tipo (`-` archivo, `d` directorio) y luego vienen tres ternas: **propietario**, **grupo** y **resto**. Cada terna dice si se puede leer (`r`), escribir (`w`) y ejecutar (`x`); en un directorio, `x` significa poder entrar en él.

En notación **octal**, `r`=4, `w`=2 y `x`=1, sumados por terna: `rw-r--r--` es **644**, `rwx------` es **700** y `rw-------` es **600**.

- `chmod 600 archivo` fija los permisos exactos.
- `chmod u+x archivo` añade ejecución al propietario (`u` propietario, `g` grupo, `o` otros, `a` todos; `+`, `-` o `=`).
- `chown usuario:grupo archivo` cambia el propietario. Solo root puede regalar archivos, así que se usa con **sudo**, que ejecuta una orden con privilegios de administrador.

En el taller, tu usuario `forja` puede usar `sudo` sin contraseña. En un servidor real te la pedirá.

## Reto

1. `~/secretos/clave.txt`: que solo su propietario pueda leerlo y escribirlo (**600**).
2. `~/scripts/respaldo.sh`: que su propietario pueda **ejecutarlo**, sin dar permiso de escritura a nadie más.
3. `/srv/compartido` (hoy de root): que su propietario y su grupo sean **forja**.

## Solución explicada

```
chmod 600 ~/secretos/clave.txt
chmod u+x ~/scripts/respaldo.sh          # 644 → 744
~/scripts/respaldo.sh                    # ahora se ejecuta: "respaldo listo"
sudo chown forja:forja /srv/compartido
ls -ld /srv/compartido
```

`ls -ld` muestra los datos del directorio en sí, no de su contenido.

## Errores comunes

- **`chmod 777` «para que funcione»**: cualquiera podría modificar o reemplazar el archivo. Da el mínimo permiso necesario.
- **`chmod +x` sin indicar quién**: lo da a todos (salvo lo que impida la umask). Aquí sirve, pero acostúmbrate a ser explícito.
- **`chown` sin sudo**: «Operation not permitted». Solo root cambia el propietario.
- **`sudo` para todo**: crea archivos de root en tu carpeta que luego no podrás editar. Úsalo solo cuando haga falta.
