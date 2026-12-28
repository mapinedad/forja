## Caso real

El blog del equipo vive en un servidor Git compartido. Un compañero acaba de corregir la portada; tú tienes que escribir un artículo, subirlo y proponer otro cambio en una rama para que lo revisen en una *pull request*.

## Concepto

Un **remoto** es otra copia del repositorio, normalmente en un servidor (GitHub, GitLab o uno propio). Se nombra con un alias; el habitual es `origin`.

| Orden | Qué hace |
|---|---|
| `git remote -v` | lista los remotos y sus URL |
| `git clone URL` | copia un repositorio remoto y deja `origin` configurado |
| `git pull` | trae los commits nuevos del remoto y los integra en tu rama |
| `git push` | sube tus commits al remoto |
| `git push -u origin rama` | sube una rama nueva y la deja enlazada a la remota |

Git rechaza un `push` si el remoto tiene commits que tú no tienes («fetch first»): primero `git pull`, luego `git push`.

Una **pull request** (en GitHub; *merge request* en GitLab) no es una orden de Git: es una petición en la web para que revisen y fusionen tu rama. El paso previo es siempre el mismo: subir la rama con `git push -u origin rama`.

En el taller, el «servidor» es un repositorio desnudo (*bare*: sin archivos de trabajo) en `~/servidor/blog.git`. Funciona exactamente igual que uno en internet.

## Reto

En `~/blog`:

1. Trae el commit de tu compañero.
2. Crea `articulos/git.md` (con el contenido que quieras), haz commit con el mensaje `Nuevo artículo sobre Git` en `main` y súbelo.
3. Crea la rama `borrador`, haz en ella al menos un commit y publícala en el remoto.

## Solución explicada

```
cd ~/blog
git status                    # «Your branch is behind 'origin/main' by 1 commit»
git pull
mkdir -p articulos
echo "# Aprende Git" > articulos/git.md
git add articulos/git.md
git commit -m "Nuevo artículo sobre Git"
git push
git switch -c borrador
echo "idea: ramas" > ideas.txt
git add ideas.txt
git commit -m "Ideas para el próximo artículo"
git push -u origin borrador
```

En GitHub, después del último `push` aparece un botón para abrir la pull request de `borrador`.

## Errores comunes

- **`push` rechazado**: alguien subió antes que tú. Haz `git pull` y vuelve a intentarlo.
- **`git push` en una rama nueva sin `-u origin rama`**: «has no upstream branch».
- **Hacer `git pull` con cambios sin guardar** que chocan con los del remoto: haz commit antes.
- **Confundir el remoto con tu copia**: los commits no llegan al servidor hasta que haces `push`.
