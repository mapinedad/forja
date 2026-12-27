## Caso real

Ana entra hoy al equipo. Necesita su propia cuenta en el servidor de pruebas, con su carpeta y su shell, y acceso a los archivos del grupo de desarrollo, igual que tú.

## Concepto

Cada usuario tiene un **UID** numérico, un **grupo principal** y, opcionalmente, **grupos suplementarios**. Están en `/etc/passwd` (usuarios) y `/etc/group` (grupos); las contraseñas van aparte, en `/etc/shadow`.

- `id [usuario]` muestra uid, gid y grupos; `groups` solo los grupos.
- `sudo groupadd NOMBRE` crea un grupo.
- `sudo useradd [opciones] NOMBRE` crea un usuario: `-m` crea su carpeta personal (copiando `/etc/skel`), `-s` elige el shell y `-G` lo añade a grupos.
- `sudo usermod -aG GRUPO USUARIO` añade un usuario existente a un grupo. La `-a` (*append*) es crucial.
- `getent passwd ana` y `getent group desarrollo` consultan las bases de usuarios y grupos.

**sudo** ejecuta una orden como root si tu usuario tiene permiso (en Debian, pertenecer al grupo `sudo`). Los cambios de grupo de **tu** usuario se aplican al abrir una sesión nueva.

## Reto

1. Crea el grupo `desarrollo`.
2. Crea el usuario `ana` con carpeta personal `/home/ana`, shell `/bin/bash` y miembro de `desarrollo`.
3. Añade tu usuario `forja` al grupo `desarrollo` sin quitarlo de los suyos.

## Solución explicada

```
sudo groupadd desarrollo
sudo useradd -m -s /bin/bash -G desarrollo ana
sudo usermod -aG desarrollo forja
id ana
getent group desarrollo       # desarrollo:x:1001:ana,forja
```

Debian crea además un grupo principal con el mismo nombre que el usuario (`ana`).

## Errores comunes

- **`useradd` sin `-m`**: el usuario existe, pero sin carpeta personal.
- **Sin `-s /bin/bash`**: Debian asigna `/bin/sh`, un shell más limitado.
- **`usermod -G` sin `-a`**: reemplaza todos los grupos suplementarios. Si lo haces con tu usuario, podrías salir del grupo `sudo`.
- **Esperar que `id` refleje el grupo nuevo** en tu sesión actual: hace falta abrir otra (`exit` y `forja shell` de nuevo). `id forja` sí lo muestra.
