## Caso real

Acabas de entrar a tu primer trabajo técnico y te dan acceso a un servidor. No hay ventanas ni ratón: solo una terminal. Todo lo que harás en Forja (Docker, Kubernetes, Terraform) se maneja así, escribiendo órdenes.

## Concepto

La **terminal** es un programa que te deja hablar con el sistema escribiendo. El **shell** (aquí, `bash`) lee lo que escribes, lo interpreta y ejecuta la orden. El **prompt** es el texto que aparece antes del cursor (por ejemplo `forja@taller:~$`): te dice quién eres, en qué máquina estás y en qué carpeta.

Una **orden** tiene esta forma:

```
orden  argumento1  argumento2
```

- `echo Hola` muestra «Hola».
- `whoami` muestra tu usuario.
- `touch notas.txt` crea un archivo vacío llamado `notas.txt`.
- `clear` limpia la pantalla e `history` muestra lo que escribiste.

Con `>` mandas lo que una orden imprime a un archivo en vez de a la pantalla: `echo Hola > saludo.txt`. Si el archivo existía, se reemplaza. Lo verás a fondo en la misión de tuberías.

Si el texto lleva espacios o comas, enciérralo entre comillas: `echo "Hola, mundo"`.

## Reto

En tu carpeta personal (donde empiezas):

1. Crea un archivo **vacío** llamado `hola.txt`.
2. Crea un archivo `saludo.txt` cuyo contenido sea exactamente la línea `Hola, Forja`.

Valida con **Validar** (o `forja check` en modo real, desde otra terminal o tras salir con `exit`).

## Solución explicada

```
touch hola.txt
echo "Hola, Forja" > saludo.txt
cat saludo.txt
```

- `touch` crea el archivo si no existe (si existe, solo actualiza su fecha).
- `echo` imprime su argumento seguido de un salto de línea; `>` lo guarda en `saludo.txt`.
- `cat saludo.txt` muestra el contenido para que lo compruebes tú mismo.

El juego no mira lo que escribiste: lee el contenido real de los archivos.

## Errores comunes

- **Mayúsculas y signos**: `hola, forja` no es `Hola, Forja`. Para el sistema son textos distintos.
- **Olvidar las comillas** con caracteres especiales del shell como `!`, `*` o `$`. Con texto normal funcionan igual, pero acostúmbrate a usarlas.
- **Usar `>>` en vez de `>`**: `>>` añade al final; si repites la orden, el archivo tendrá dos líneas.
- **Crear los archivos en otra carpeta**: el reto los busca en `/home/forja`. `cd` sin argumentos te devuelve a tu carpeta personal.
