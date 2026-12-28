## Caso real

La API empezó a cortar las peticiones lentas y nadie recuerda por qué. Además, alguien dejó un cambio a medias en el servidor. Tienes que limpiar ese cambio y encontrar el commit culpable en el historial.

## Concepto

| Orden | Qué muestra |
|---|---|
| `git status` | archivos modificados, preparados y sin seguimiento |
| `git diff` | cambios del directorio de trabajo que aún **no** has preparado |
| `git diff --staged` | cambios preparados para el próximo commit |
| `git log` | historial completo; `--oneline` en una línea por commit; `-n 3` los tres últimos |
| `git show HASH` | el mensaje y los cambios de un commit |
| `git restore archivo` | descarta los cambios locales y vuelve a la versión del último commit |

En un *diff*, las líneas que empiezan por `-` se quitaron y las que empiezan por `+` se añadieron. Un commit se puede nombrar por su hash abreviado (los 7 primeros caracteres), por `HEAD` (el último) o por `HEAD~1`, `HEAD~2`... (los anteriores).

`git restore` **no se puede deshacer**: lo que descartas no estaba guardado en ningún commit.

## Reto

En `~/app`:

1. Hay un cambio sin guardar en `app.conf`. Míralo y **descártalo**.
2. Encuentra el commit que cambió el `timeout` de 30 a 5 y guarda su **mensaje exacto** en `~/culpable.txt`.

No hagas commits nuevos.

## Solución explicada

```
cd ~/app
git status
git diff                     # +depuracion=true: el cambio a medias
git restore app.conf
git log --oneline            # tres commits
git show HEAD~1              # -timeout=30 / +timeout=5
echo "Ajusta el timeout para las pruebas" > ~/culpable.txt
```

Si no sabes cuál es, recorre los commits con `git show` uno a uno, o usa `git log -p`, que muestra todos los cambios de golpe (en el taller real).

## Errores comunes

- **Hacer commit del cambio a medias** en vez de descartarlo.
- **Copiar el hash en vez del mensaje**, o el mensaje con otras palabras.
- **Confundir `git diff` con `git diff --staged`**: si no ves nada, quizá el cambio ya está preparado.
- **`git restore .` sin mirar antes**: descarta *todos* los cambios locales de la carpeta.
