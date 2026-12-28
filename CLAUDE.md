# CLAUDE.md: cómo trabajar en Forja

Juego open source (Apache-2.0) para aprender Docker, Kubernetes, Helm, OpenTofu/Terraform, Ansible, CI/CD, observabilidad y seguridad mediante laboratorios emulados (web) y reales (Codespaces y local).

## Antes de nada
1. Lee `docs/ESTADO.md`: fase actual, decisiones y pendientes.
2. Lee `docs/PLAN.md`: entregables y criterios de salida de la fase.
3. Si tocas seguridad, rutas de la API, sondas o escenarios, lee `docs/MODELO-AMENAZAS.md` y actualízalo.

## Reglas no negociables
- No inventar comandos, flags, APIs ni versiones: verificarlos en la documentación oficial y citarla.
- No presentar placeholders como terminados. Si algo no se pudo probar, decirlo.
- Mostrar la salida real de las pruebas al cerrar una tarea.
- Validar el **estado**, nunca el texto del comando.
- El emulador nunca ejecuta comandos reales: `os/exec` no debe aparecer en las dependencias del binario WASM.
- El modo real nunca toca `~/.kube/config` ni recursos del usuario sin etiqueta o nombre de Forja.
- Las misiones son datos: sin plantillas ejecutables ni campos de shell. `solucion/*.sh` solo se ejecuta en la CI.
- Cada misión necesita una solución correcta (pasa) y otra incorrecta (falla) en cada modo declarado.
- Toda fase termina ejecutable, probada y documentada, y espera la aprobación del usuario.
- Al terminar cualquier sesión, actualizar `docs/ESTADO.md`.

## Fuente única de datos
- `curriculum/matriz.yaml` + `curriculum/examenes.yaml` + `missions/` generan `docs/MATRIZ-COBERTURA.md`.
- Comando: `make matriz` (`cmd/forja-matriz`). `make matriz-check` falla si el `.md` está desactualizado o si una misión no cuadra con la matriz.

## Mapa del código
- `internal/mission` (carga estricta), `internal/check` (aserciones), `internal/game` (validar, XP), `internal/progress`.
- `internal/emu/*` (emulador; se compila a WASM: nada de `os/exec` ni `net`), `internal/api` (puente JSON y método `cargar`), `cmd/forja-wasm`.
- Un WASM por módulo (D22): `internal/emu/mod_prereq.go` (etiqueta `forja_prereq`: Git y jq) y `mod_contenedores.go` (`forja_contenedores`: Docker y Kubernetes). Sin etiqueta se compilan todos (CLI y pruebas). El módulo de cada misión lo deduce `Mision.Modulo()`. Un emulador nuevo va en su propio `mod_*.go`, con su entrada en `mission.Modulos` y en `MODULOS` del Makefile. `make test-modulos` prueba cada módulo por separado.
- Las misiones no van dentro del WASM: `cmd/forja-catalogo -paquetes` genera `misiones.json` (con el índice) y `misiones-<módulo>.json`.
- `internal/real` (sondas de solo lectura, kind, escenario, propiedad), `internal/server` (`forja ui`), `cmd/forja`.
- `internal/golden` + `test/golden/` (salida real capturada en CI, comparada con el emulador).
- `web/` (TypeScript + xterm.js; `make web`, `make e2e`).
- Pruebas reales: `test/real/*.sh`, solo en CI o devcontainer (crean y borran contenedores y un clúster kind).

## Cómo obtener datos de la CI desde esta sesión
- `gh api repos/mapinedad/forja/actions/...` funciona para leer runs, jobs y logs. La descarga de artefactos está bloqueada por el proxy: `real.yml` vuelca el golden en el log (`=== GOLDEN ...`).
- No se pueden borrar ramas por la API; `git push --delete` tampoco funcionó.

## Entorno conocido
- Go 1.27.5, Node 22 y Google Chrome disponibles (Playwright local: `FORJA_CHROME=1 npx playwright test`). Cliente de Docker sin daemon.
- Registros de contenedores (Docker Hub, ghcr.io), dl.k8s.io y CDNs de Playwright bloqueados: lo real se prueba en Actions.
- `proxy.golang.org` y `sum.golang.org` accesibles desde el 2026-12-24; `git` contra github.com, npm y PyPI funcionan.

## Idioma
Español primero: código con identificadores en inglés o español de forma consistente por paquete, y documentación y contenido en español.
