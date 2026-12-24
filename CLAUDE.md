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
- `curriculum/matriz.yaml` + `curriculum/examenes.yaml` generan `docs/MATRIZ-COBERTURA.md`.
- Comando: `python3 tools/matriz.py` (se portará a Go en la fase 1). `--check` falla si el `.md` está desactualizado.

## Entorno conocido (sesión de diseño)
- Go 1.27.5 y Node 22 disponibles. Cliente de Docker sin daemon.
- `proxy.golang.org` y `sum.golang.org` accesibles desde el 2026-12-24; `git` contra github.com, npm y PyPI funcionan.

## Idioma
Español primero: código con identificadores en inglés o español de forma consistente por paquete, y documentación y contenido en español.
