## Caso real

Revisando la API descubres que alguien versionó un archivo con contraseñas, y que `git status` está lleno de registros y dependencias que no deberían subirse nunca. Toca poner orden antes del próximo `push`.

## Concepto

**`.gitignore`** lista patrones de archivos que Git no debe seguir:

```
# comentarios con #
.env            # un archivo concreto (en cualquier carpeta)
*.log           # comodín
node_modules/   # una carpeta entera (barra final)
/build          # solo en la raíz del repositorio
!importante.log # excepción
```

- `git status --ignored` muestra también lo ignorado.
- `git check-ignore -v archivo` dice qué regla lo ignora (en el taller real).
- `.gitignore` **solo afecta a archivos no versionados**. Si un archivo ya está en el repositorio, hay que sacarlo del índice: `git rm --cached archivo` (sin `--cached`, Git también lo borraría de tu disco).

**Un secreto que llegó a un commit sigue en el historial** aunque lo borres después. En un proyecto real hay que **rotarlo** (cambiar la contraseña) y, si hace falta, reescribir el historial con herramientas como `git filter-repo`. Lo mejor es no versionarlo nunca: `.env` en `.gitignore` desde el primer día.

## Reto

En `~/api`:

1. Crea un `.gitignore` que ignore `.env`, todos los `*.log`, la carpeta `node_modules/` y `config/secretos.env`.
2. Saca `config/secretos.env` del repositorio **sin borrarlo** de tu disco.
3. Haz commit de todo para que `git status` quede limpio.

## Solución explicada

```
cd ~/api
git status                       # .env, app.log y node_modules/ como «Untracked»
printf '.env\n*.log\nnode_modules/\nconfig/secretos.env\n' > .gitignore
git rm --cached config/secretos.env
git add .gitignore
git commit -m "Ignora secretos y archivos generados"
git status --ignored
ls config                        # secretos.env sigue en tu disco
```

## Errores comunes

- **`git rm` sin `--cached`**: borra también el archivo local.
- **Añadir a .gitignore un archivo ya versionado** y esperar que desaparezca del repositorio: hay que hacer `git rm --cached`.
- **`git add .` antes de crear el .gitignore**: versionas justo lo que querías evitar.
- **Pensar que borrar el secreto en un commit nuevo basta**: sigue en el historial. Rota la credencial.
