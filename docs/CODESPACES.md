# Jugar en GitHub Codespaces

Codespaces te da una máquina en la nube con Docker, kind y kubectl ya instalados (definida en `.devcontainer/`). **Usa tu propia cuota de GitHub.**

## Cuánto consume

Según la documentación de GitHub, consultada el 2026-12-23 ([fuente](https://docs.github.com/en/billing/concepts/product-billing/github-codespaces)):

| Plan | Almacenamiento incluido | Horas de cómputo incluidas |
|---|---|---|
| GitHub Free (cuenta personal) | 15 GB-mes | 120 core-hours |
| GitHub Pro | 20 GB-mes | 180 core-hours |

- El devcontainer pide **2 núcleos y 8 GB de RAM**: cada hora de juego gasta **2 core-hours**, así que con Free tienes unas **60 horas al mes**.
- El **almacenamiento se cobra mientras el Codespace exista**, aunque esté detenido.

## Empezar

1. En el repositorio: **Code → Codespaces → Create codespace on main**.
2. Espera a que termine `post-create` (instala kind v0.33.0 y compila `forja`).
3. En la terminal: `forja doctor`, `forja list`, `forja start docker-001-primer-contenedor`.
4. Opcional: `forja ui --puerto 8800` y abre el enlace que imprime. Deja el puerto como **privado** (es lo predeterminado); además, la interfaz exige el token de sesión.

## Al terminar: detener y borrar

- **Detener** (deja de gastar horas de cómputo): `gh codespace stop -c "$CODESPACE_NAME"`, o en https://github.com/codespaces, menú `···` → *Stop codespace*.
- **Borrar** (deja de gastar almacenamiento): `gh codespace delete -c "$CODESPACE_NAME"`, o desde el mismo menú → *Delete*.
- Antes de borrarlo, guarda tu progreso: `forja export progreso.json` y descarga el archivo.

`forja codespace` muestra este resumen dentro del propio Codespace.

## Lista de verificación manual (fase 1)

La CI ejecuta el mismo devcontainer en GitHub Actions, pero no puede crear un Codespace real. Por eso se comprueba a mano una vez. **Hecho el 2026-12-28: todo funcionó** (informe del usuario).

- [ ] El Codespace se crea con 2 núcleos y 8 GB, y `forja doctor` sale en verde.
- [ ] `docker-001-primer-contenedor` y `k8s-010-deployment` se completan con `forja check`.
- [ ] `forja ui --puerto 8800`: el puerto aparece como privado y la interfaz funciona por la URL `*.app.github.dev` (valida Host y Origin).
- [ ] `forja clean --all` borra el clúster kind y el contenedor de la misión.

### Añadido en la fase 2a: el taller

- [ ] `forja start prereq-001-terminal` construye la imagen `forja-taller:…` (la primera vez tarda unos minutos) y arranca el contenedor `forja-taller`.
- [ ] `forja shell` abre una terminal como `forja@taller`. Ahí crea lo que pide la misión. Con `forja hint` ves las pistas.
- [ ] Sal con `exit`. `forja check` primero falla sin la solución y después pasa con ella.
- [ ] `forja start prereq-022-http` arranca además `forja-svc-web`, y dentro del taller `curl -s http://web.forja.test/api/estado.json` responde.
- [ ] `docker ps -a --filter label=io.github.mapinedad.forja.mision`: solo aparecen contenedores de Forja. `forja clean --all` los borra junto con la red `forja-red`.
