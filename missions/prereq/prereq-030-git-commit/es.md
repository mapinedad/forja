## Caso real

Llevas días editando una web y ayer rompiste algo sin saber qué cambiaste. Con control de versiones tendrías cada versión guardada, con fecha, autor y motivo, y podrías volver atrás en segundos.

## Concepto

**Git** guarda instantáneas de una carpeta llamadas **commits**. Cada commit tiene un identificador (hash), un autor, una fecha y un mensaje.

Los archivos pasan por tres zonas:

1. **Directorio de trabajo**: los archivos tal como los editas.
2. **Área de preparación** (*staging* o índice): lo que irá en el próximo commit. Se añade con `git add`.
3. **Repositorio** (`.git/`): los commits guardados, con `git commit`.

| Orden | Qué hace |
|---|---|
| `git config --global user.name "Nombre"` | tu nombre en los commits (una vez por máquina) |
| `git config --global user.email correo` | tu correo |
| `git init` | convierte la carpeta actual en un repositorio |
| `git status` | qué ha cambiado y qué está preparado |
| `git add archivo` / `git add .` | prepara un archivo / todo |
| `git commit -m "mensaje"` | guarda lo preparado como un commit |
| `git log` | historial de commits |

La rama inicial del taller se llama `main`.

## Reto

1. Configura tu nombre y tu correo en Git (pueden ser inventados).
2. Convierte `~/web` en un repositorio Git.
3. Guarda **los dos** archivos (`index.html` y `estilo.css`) en un único commit con el mensaje `Primera versión`.

## Solución explicada

```
git config --global user.name "Tu Nombre"
git config --global user.email tu@correo.invalid
cd ~/web
git init
git status            # los dos archivos aparecen como «Untracked»
git add .
git status            # ahora están en «Changes to be committed»
git commit -m "Primera versión"
git log --oneline
```

`--global` guarda la configuración en `~/.gitconfig` y sirve para todos tus repositorios.

## Errores comunes

- **«Author identity unknown»**: faltan `user.name` o `user.email`.
- **Hacer `git init` en la carpeta equivocada** (por ejemplo en `~`): todo tu directorio personal quedaría versionado. Si pasa, borra la carpeta `.git` que creaste.
- **Olvidar `git add`**: `git commit` responde «nothing added to commit».
- **Mensajes como «cambios» o «asdf»**: el mensaje explica *por qué* cambió algo. Tu yo del futuro lo agradecerá.
