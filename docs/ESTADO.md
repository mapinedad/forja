# Estado del proyecto

**Fase actual:** 1, corte vertical. **Terminada; pendiente de tu aprobación** para empezar la fase 2.
**Última actualización:** 2026-12-24
**Rama:** `fase-1` (sin fusionar a `main`; `main` tiene el diseño de la fase 0).

## Decisiones tomadas
| ID | Decisión | Fecha |
|---|---|---|
| D1 | Apache-2.0 para código y contenido; titular "Marcos Pineda y colaboradores de Forja"; DCO | 2026-12-24 |
| D2 | Costo de servidores cero (GitHub Pages; el cómputo real lo aporta el jugador) | 2026-12-23 |
| D3 | Emulador para los niveles 0–2 completos y una selección de 3–4; el resto, solo modo real | 2026-12-23 |
| D4 | Real local: 8 GB / 4 núcleos; web: 4 GB / 2 Mbps | 2026-12-23 |
| D5 | OpenTofu incluido, Terraform opcional; HCP Terraform solo como teoría | 2026-12-23 |
| D6 | Misiones de terceros solo por PR; sin carga remota mientras el juego corre | 2026-12-23 |
| D7 | Pruebas reales en GitHub Actions sobre `mapinedad/forja` (público) | 2026-12-24 |
| D8 | kind por defecto (fidelidad kubeadm para CKA y CKS); k3d como modo ligero opcional | 2026-12-24 |
| D9 | Sondas como lista cerrada de comandos de solo lectura; el emulador produce el mismo JSON | 2026-12-24 |
| D10 | Clúster fijado en Kubernetes 1.37.0 (`kindest/node` por digest), la versión de los exámenes | 2026-12-24 |
| D11 | Nombre: Forja | 2026-12-24 |
| D12 | API de `forja ui` con 8 rutas cerradas (se añadieron "ver misión" y "pista") | 2026-12-24 |
| D13 | CSP con `style-src 'unsafe-inline'` solo para estilos (xterm.js inyecta `<style>`); scripts estrictos | 2026-12-24 |
| D14 | La solución explicada se desbloquea al superar la misión o tras usar las 3 pistas | 2026-12-24 |

## Fase 1: qué se entregó
- **Motor (Go):** `mission` (carga estricta + validación estructural previa del YAML), `check` (aserciones declarativas), `game`, `progress`, `limits`, `yamlseguro`.
- **Emulador** (WASM, 1,71 MB gzip): shell acotado, subconjunto de Docker y kubectl, controladores Deployment/ReplicaSet y reloj discreto. Detalle en [`EMULADOR.md`](EMULADOR.md).
- **CLI `forja`:**
  - Comandos: `doctor`, `list`, `show`, `start`, `env`, `check`, `hint`, `reset`, `clean`, `ui`, `codespace`, `export`, `import`.
  - Clúster kind con kubeconfig propio y guardas de identidad.
  - Antes de borrar algo, exige demostrar que lo creó Forja.
- **`forja ui`:** escucha en 127.0.0.1 con token, valida Host y Origin, 8 rutas, límites.
- **Web:** TypeScript + xterm.js con el motor en un Web Worker, panel de misión, pistas graduadas, XP, progreso en IndexedDB con exportar e importar, Service Worker, CSP.
- **Misiones:** `docker-001-primer-contenedor` (D-002, D-004) y `k8s-010-deployment` (K-006), en los tres modos.
- **CI:**
  - `ci.yml`: Go, web, macOS/Windows y lint de workflows.
  - `real.yml`: modo local y devcontainer.
  - `security.yml`, `pages.yml` y `enlaces.yml` (semanal).
  - Todas las Actions fijadas por SHA.
- **Documentación:** README, CONTRIBUTING, SECURITY, CODE_OF_CONDUCT, NOTICE, EMULADOR, GUIA-MISIONES, CODESPACES.

## Criterios de salida de la fase 1 (resultado real en CI, commit `3b6abc3`)
| Criterio | Resultado | Evidencia |
|---|---|---|
| Correcta pasa / incorrecta falla, modo **emulado** | ✓ 2 misiones × 2 casos | Go `TestSolucionesEnEmulador` + Playwright `misiones.spec.ts` (teclado + botón Validar) |
| Correcta pasa / incorrecta falla, modo **local** | ✓ | `real.yml` › modo local: "Todas las misiones reales: correcta pasa, incorrecta falla." (Docker 28.0.4, kind v0.33.0, kubectl v1.37.3) |
| Correcta pasa / incorrecta falla, modo **Codespaces** | ✓ aproximado | `real.yml` › mismo devcontainer en Actions (Docker 29.10.2, kind v0.33.0). **Falta la prueba manual en un Codespace real** ([lista](CODESPACES.md)) |
| Emulador = salida real normalizada | ✓ | `TestEmuladorIgualQueReal` contra `test/golden/` y contra la captura recién hecha en cada run |
| Presupuestos | ✓ | WASM 1714 KB (máx. 2560); JS+CSS 97,5 KB (máx. 300); carga total 1820 KB (máx. 3277); texto 0,8 s (máx. 2); terminal 8,6 s (máx. 12); caché 0,2 s (máx. 1,5); motor 8,6 MB tras 10 000 comandos; `forja ui` 21,9 MB tras 30 000 peticiones |
| Seguridad T1, T2, T3, T6, T7, T8, T15 | ✓ | `internal/server`, `internal/mission`, `internal/yamlseguro`, `internal/real`, `test/real/seguridad.sh`, `seguridad.spec.ts` |
| Unitarias, `-race`, fuzz (30 s × 9 objetivos) | ✓ | `ci.yml` › go |
| Accesibilidad (axe-core, WCAG 2.2 AA) | ✓ sin violaciones graves ni críticas | `seguridad.spec.ts` |
| govulncheck, npm audit, gitleaks, licencias, SBOM | ✓ | `security.yml` |
| macOS y Windows | ✓ compilación + unitarias | Windows en cada push; macOS verde en `dffa410`. Desde entonces corre solo en `main` y cada semana, porque en ramas el runner de macOS no se asignó a tiempo y GitHub canceló el job. **Sin pruebas reales automáticas** (limitación de los runners) |

## Hallazgos de la fase 1
- **YAML adversario (corregido):** un `mision.yaml` de 60 KB con 12 000 claves agotaba la memoria de go-yaml (más de 700 MB). Ahora `internal/yamlseguro` valida la estructura antes de decodificar, tanto en misiones como en `kubectl apply` del emulador.
- **Fidelidad:** la primera comparación con el golden detectó que Kubernetes 1.37 publica `status.terminatingReplicas: 0`. Se corrigió el emulador; ahora coincide campo a campo.
- **Rendimiento:** registrar el Service Worker en la primera visita duplicaba la descarga (15,7 s a 2 Mbps). Ahora se registra después de cargar el motor: 8,6 s.
- **Fuzzing:** en la CI algunos objetivos muestran "0/sec" durante tramos largos. Es la fase de minimización del fuzzer, muy lenta con go-yaml instrumentado; las entradas capturadas se ejecutan en milisegundos fuera del fuzzer.

## Pendiente
**Requiere acción tuya:**
- Aprobar la fase 1 y fusionar el PR #1 (`fase-1` → `main`).
- Activar GitHub Pages con origen "GitHub Actions" (*Settings → Pages*) para publicar el sitio. `pages.yml` solo corre en `main`.
- Activar *Private vulnerability reporting* en el repositorio (`/settings/security_analysis` del repo). La API confirma que sigue desactivado (`{"enabled":false}`). El correo de contacto (terransoftware@gmail.com) ya está en `SECURITY.md` y `CODE_OF_CONDUCT.md`.
- Prueba manual en un Codespace real ([lista de verificación](CODESPACES.md)).
- Borrar la rama `tmp-digests`: la creé para resolver digests y el proxy de esta sesión no me deja borrarla.

**Técnico:**
- Requisitos medidos en la CI (`MEDICION` en `real.yml`, run del commit `22db783`): el contenedor `forja-web` usa 5,3 MiB y el nodo kind 564,5 MiB y 6 % de CPU en reposo con 3 réplicas. Los valores declarados (256 MB y 2048 MB) los cubren con margen; se afinarán cuando haya más misiones.
- El devcontainer instala solo lo que necesita la fase 1 (Docker, Go, kind, kubectl, Helm). OpenTofu y ansible-core entran en sus fases (6 y 7). **Desviación** respecto al plan, que los listaba en la fase 1.
- Pruebas reales en macOS y Windows/WSL2: solo manuales.
- Amenazas sin cubrir todavía: T4 (política de manifiestos), T9 (límites de contenedores propios), T12 (releases firmadas), T13 (aviso de puerto público).

## Limitaciones conocidas
- En esta sesión no hay daemon de Docker ni acceso a registros: todo lo real se prueba en GitHub Actions.
- El proxy de la sesión bloquea la descarga de artefactos de Actions; por eso `real.yml` vuelca el golden en el log.
