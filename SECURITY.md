# Política de seguridad

## Reportar una vulnerabilidad

**No abras un issue público.** Usa una de estas vías:

1. Reporte privado de GitHub: pestaña **Security** → **Report a vulnerability** de este repositorio.
2. Correo a **terransoftware@gmail.com** con el asunto «Seguridad Forja».

Incluye los pasos para reproducirla y el impacto.

Objetivo de respuesta: acuse de recibo en 7 días y evaluación inicial en 14.

## Alcance

Interesan especialmente:

- Que el **emulador** (WebAssembly) ejecute algo real o acceda a la red.
- Que una **misión** (contenido de un PR) consiga ejecutar código, crear cargas privilegiadas o leer o escribir fuera de lo permitido.
- Que **`forja ui`** acepte peticiones de otros orígenes u hosts, sin token, o exponga ejecución de comandos.
- Que el **modo real** modifique `~/.kube/config`, otros contextos o clústeres, o recursos de Docker que no creó.
- Fugas de datos: el juego no debe enviar nada a terceros.
- Cadena de suministro: dependencias, imágenes o workflows de CI.

El modelo de amenazas completo, con mitigaciones y pruebas, está en [docs/MODELO-AMENAZAS.md](docs/MODELO-AMENAZAS.md).

## Versiones soportadas

Solo la rama `main` y la última release.
