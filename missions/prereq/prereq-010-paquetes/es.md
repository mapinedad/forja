## Caso real

Necesitas una herramienta que no viene con el sistema y, de paso, el equipo de seguridad pide quitar los programas que no se usan del servidor de pruebas.

## Concepto

En Debian y Ubuntu el software se instala en **paquetes** desde **repositorios** oficiales, con el gestor `apt`:

| Orden | Qué hace |
|---|---|
| `sudo apt update` | descarga los **índices**: qué paquetes y versiones hay |
| `apt search PALABRA` | busca en los índices |
| `apt show PAQUETE` | describe un paquete |
| `sudo apt install PAQUETE` | instala, con sus dependencias |
| `sudo apt remove PAQUETE` | desinstala (`purge` borra también su configuración) |
| `apt list --installed` | lista lo instalado |
| `sudo apt upgrade` | actualiza lo instalado |

`update` no instala nada: solo refresca la lista. Las imágenes de contenedor suelen venir **sin índices** para ocupar menos, así que lo primero es `apt update`.

Instalar o quitar software cambia el sistema, así que necesitas `sudo`. En scripts se añade `-y` para no tener que confirmar.

En modo emulado, el repositorio es una simulación con unos pocos paquetes. En el taller real, `apt` descarga de verdad desde los servidores de Debian (hace falta conexión a internet).

## Reto

1. Instala el paquete `tree` (muestra carpetas en forma de árbol).
2. Desinstala el paquete `nano`.

## Solución explicada

```
sudo apt update
sudo apt install -y tree
tree ~
sudo apt remove -y nano
command -v nano || echo "nano ya no está"
```

`command -v` imprime la ruta de una orden y falla si no existe; con `||` se ejecuta la parte derecha solo si falla la izquierda.

## Errores comunes

- **«Unable to locate package»**: falta `sudo apt update`, o el nombre del paquete está mal escrito.
- **Sin sudo**: «Could not open lock file... are you root?».
- **Confundir `apt update` con `apt upgrade`**: el primero refresca índices; el segundo actualiza lo instalado.
- **Quitar paquetes que otros necesitan**: lee la lista «The following packages will be REMOVED» antes de confirmar.
