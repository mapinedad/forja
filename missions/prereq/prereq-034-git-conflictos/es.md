## Caso real

Tú subiste el límite de conexiones en main; un compañero cambió el puerto y también tocó el límite en su rama. Al fusionar, Git no sabe qué valor elegir: es un **conflicto**. Además, la rama de documentación se quedó atrás y el equipo quiere un historial lineal.

## Concepto

Hay **conflicto** cuando las dos ramas cambian las mismas líneas de un archivo. Git se detiene y marca la zona:

```
<<<<<<< HEAD
lo que hay en tu rama
=======
lo que viene de la otra rama
>>>>>>> colega
```

Para resolverlo: edita el archivo y deja el contenido correcto **sin las marcas**, prepáralo con `git add` y termina con `git commit`. `git merge --abort` cancela la fusión y vuelve al estado anterior.

**Rebase** es la alternativa a fusionar: `git rebase main`, ejecutado desde una rama, reaplica sus commits uno a uno *encima* de main, como si la rama hubiera empezado ahí. El historial queda lineal, pero los commits reaplicados son nuevos (cambian sus hashes).

Regla de oro: **no hagas rebase de commits que ya compartiste** con otros (que ya subiste con `push`), porque reescribes una historia que ellos tienen.

Si un rebase choca, resuelve igual que en una fusión y sigue con `git rebase --continue` (o cancela con `git rebase --abort`).

## Reto

En `~/config`:

1. Fusiona la rama `colega` en `main` y resuelve el conflicto de `servidor.conf` para que quede exactamente así:

   ```
   puerto=8443
   max_conexiones=100
   registro=info
   ```

2. Rebasa la rama `docs` sobre `main` y fusiónala en `main` con avance rápido (sin commit de fusión).
3. Termina en `main`.

## Solución explicada

```
cd ~/config
git merge colega                     # CONFLICT (content): Merge conflict in servidor.conf
nano servidor.conf                   # deja puerto=8443, max_conexiones=100, registro=info
git add servidor.conf
git commit --no-edit                 # commit de fusión con el mensaje propuesto
git switch docs
git rebase main                      # reaplica «Documenta la configuración» encima de main
git switch main
git merge docs                       # Fast-forward
git log --oneline
```

## Errores comunes

- **Dejar las marcas de conflicto** en el archivo y hacer commit: el programa que lo lea fallará.
- **Quedarse a mitad**: `git status` avisa de «You have unmerged paths» o de un rebase en curso.
- **Fusionar docs sin rebase**: funciona, pero crea un commit de fusión más y el historial deja de ser lineal.
- **Hacer rebase de main sobre docs** (al revés): reescribirías main, la rama compartida.
