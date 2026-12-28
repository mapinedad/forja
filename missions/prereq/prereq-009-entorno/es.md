## Caso real

Repites a diario la misma serie de órdenes. Quieres convertirla en una orden propia que funcione desde cualquier carpeta, como `ls` o `git`, y que use un ajuste guardado en tu perfil.

## Concepto

Las **variables** guardan texto: `NOMBRE=Forja` la crea (sin espacios alrededor del `=`) y `echo $NOMBRE` la lee. Con `export` pasa a ser **de entorno**: la heredan los programas y scripts que lances. `env` lista todas.

Cuando escribes una orden sin ruta, el shell la busca en las carpetas de la variable **PATH**, separadas por `:` y en orden:

```
echo $PATH
/home/forja/bin:/usr/local/bin:/usr/bin:/bin:...
command -v ls      # dónde está una orden: /usr/bin/ls
```

Lo que defines en una terminal se pierde al cerrarla. Para que persista se escribe en los archivos de arranque:

- `~/.profile` lo lee el shell de **login**. En Debian añade `~/bin` al PATH si esa carpeta existe.
- `~/.bashrc` lo leen las terminales interactivas (en el taller, `~/.profile` lo incluye).
- `source ~/.bashrc` lo vuelve a leer en la terminal actual.

Un script necesita la línea `#!/bin/bash` (el *shebang*) y permiso de ejecución.

## Reto

1. Crea `~/bin/saludo`, un script ejecutable que imprima `Hola, ` seguido del valor de `$NOMBRE`.
2. Haz que en **cualquier terminal nueva** la variable de entorno `NOMBRE` valga `Forja`.
3. Comprueba que, en una terminal nueva, `saludo` funciona desde cualquier carpeta.

## Solución explicada

```
mkdir -p ~/bin
printf '#!/bin/bash\necho "Hola, $NOMBRE"\n' > ~/bin/saludo
chmod u+x ~/bin/saludo
echo 'export NOMBRE=Forja' >> ~/.bashrc
exit                     # sal y vuelve a entrar con `forja shell` (en la web: reinicia la terminal)
saludo                   # Hola, Forja
```

Las comillas simples en `echo 'export NOMBRE=Forja'` evitan que el shell expanda nada al escribir la línea. La validación abre una terminal de login nueva, como harás tú.

## Errores comunes

- **`NOMBRE = Forja`** con espacios: el shell intenta ejecutar una orden llamada `NOMBRE`.
- **Definir la variable solo en la terminal actual**: desaparece al cerrarla.
- **Olvidar `export`**: la variable existe en tu shell, pero el script `saludo` no la hereda.
- **Escribir `>` en vez de `>>`** sobre `~/.bashrc`: borrarías su contenido anterior.
- **No abrir una sesión nueva**: `~/bin` se añade al PATH al iniciar sesión, no en caliente.
