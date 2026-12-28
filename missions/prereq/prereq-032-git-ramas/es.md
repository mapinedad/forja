## Caso real

Te piden una función nueva para la tienda, pero main debe seguir funcionando mientras trabajas. Lo normal es desarrollar en una **rama** y, cuando está lista, **fusionarla**.

## Concepto

Una **rama** es un puntero con nombre a un commit. Al hacer commit en una rama, el puntero avanza; las demás ramas no se enteran.

| Orden | Qué hace |
|---|---|
| `git branch` | lista las ramas (`*` marca la actual) |
| `git switch -c nueva` | crea una rama y se cambia a ella |
| `git switch main` | vuelve a main (también vale `git checkout main`) |
| `git merge rama` | trae a la rama actual los commits de `rama` |
| `git branch -d rama` | borra una rama ya fusionada |

Si main no avanzó mientras trabajabas, la fusión es un **fast-forward**: Git solo mueve el puntero de main. Si ambas ramas avanzaron, Git crea un **commit de fusión** con dos padres.

## Reto

En `~/tienda`:

1. Crea la rama `descuentos`.
2. En ella, crea `descuentos.txt` con la línea `NAVIDAD: 10%` y haz commit con el mensaje `Añade los descuentos`.
3. Fusiona `descuentos` en `main`.
4. Borra la rama `descuentos` y termina en `main`.

## Solución explicada

```
cd ~/tienda
git switch -c descuentos
echo "NAVIDAD: 10%" > descuentos.txt
git add descuentos.txt
git commit -m "Añade los descuentos"
git switch main              # descuentos.txt desaparece: aún no está en main
git merge descuentos         # Fast-forward
git branch -d descuentos
git log --oneline
```

## Errores comunes

- **Hacer commit en main sin querer**: mira `git status` (la primera línea dice la rama) antes de hacer commit.
- **Fusionar al revés**: `git merge` trae la rama indicada a la rama **en la que estás**.
- **Borrar la rama antes de fusionar**: `git branch -d` se niega; `-D` la borraría y perderías el trabajo.
- **Cambiar de rama con cambios sin guardar** que chocan: Git aborta el cambio para no pisarlos. Haz commit antes.
