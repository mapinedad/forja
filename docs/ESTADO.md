# Estado del proyecto

**Fase actual:** 2b (jefe X-001 y sistemas de juego), **en curso** en la rama `fase-2b`. Entrega 1 de 6 hecha: motor WASM por módulo. La 2a está aprobada y fusionada en `main` (PR #2).
**Última actualización:** 2026-12-28
**Rama:** `fase-2b`. `main` tiene las fases 1 y 2a, publicadas en https://mapinedad.github.io/forja/.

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
| D15 | Fase 2 en dos entregas: 2a (Prerrequisitos y emuladores) y 2b (X-001 y sistemas de juego) | 2026-12-26 |
| D16 | WASM compilado sin inlining (`-gcflags=all=-l`): 12 % menos (2522 → 2215 KB gzip el día de la decisión), sin impacto apreciable en el emulador | 2026-12-27 |
| D17 | Taller real = contenedor `forja-taller` construido **en la máquina del jugador** desde un Dockerfile embebido (base `debian:trixie-slim` por digest); no se publica ninguna imagen de Forja | 2026-12-27 |
| D18 | Shell emulado sobre el analizador de `mvdan.cc/sh/v3` (BSD-3) con evaluación propia; jq propio (gojq añadía ~800 KB gzip y rompía el presupuesto) | 2026-12-27 |
| D19 | Sondas del taller = mismas órdenes fijas en real (`docker exec`) y emulado (intérprete): el golden compara el mismo documento | 2026-12-27 |
| D21 | P-011: arrancar systemd de verdad (contenedor `--privileged` o VM) se decide junto con las VMs locales de la fase 10 | 2026-12-27 |
| D22 | **Un WASM por módulo y las misiones fuera del WASM** (confirmado el 2026-12-28; sustituye a la opción a). Medido sobre los 2350 KB del motor único: git y jq solo pesaban 149 KB, y un segundo módulo de Go añadía 540 KB de runtime y no podía compartir el sistema de archivos del shell. Diseño en ARQUITECTURA §8 | 2026-12-28 |
| D20 | P-011 (systemd) se practica con unidades y `systemctl enable`, sin arrancar servicios: en un contenedor el proceso 1 no es systemd. `start/status/journalctl` quedan explicados, no practicados (ver pendientes) | 2026-12-27 |

## Fase 2b, entrega 1: motor WASM por módulo (D22)
- **Módulos:** `forja-prereq.wasm` (shell, Git y jq) y `forja-contenedores.wasm` (shell, Docker y Kubernetes), compilados del mismo código con etiquetas de build. `Mision.Modulo()` deduce el módulo de cada misión y rechaza las que mezclan ambos.
- **Misiones fuera del WASM:** `misiones.json` (con el índice de XP y pistas) y `misiones-<módulo>.json`. El motor las carga con `cargar` y las valida con el cargador estricto.
- **Progreso:** se valida con el índice, así que pasar de un módulo a otro no pierde nada (`TestProgresoEntreModulos` y la e2e «cambiar de módulo conserva el progreso»).
- **Web:**
  - La lista y el progreso se pintan sin motor.
  - Al abrir una misión de otro módulo se cambia de worker, en cola para que dos clics seguidos no se pisen.
  - El service worker precarga la aplicación y el primer módulo, y guarda los demás al usarlos.
- **Medido** (gzip-9 de Node, como en la CI):

  | Medida | Ahora | Antes (motor único) |
  |---|---|---|
  | `forja-prereq.wasm` | 2212,6 KB | 2350 KB |
  | `forja-contenedores.wasm` | 2194,3 KB | 2350 KB |
  | Primera visita (aplicación más el módulo más pesado) | 2381,1 KB | — |
  | Terminal lista a 2 Mbps | 10 781 ms | 11 267 ms |
  | Visita con caché | 829 ms | — |
- **Pruebas locales:** `make vet` (sin `os/exec` ni `net` en ningún módulo, y cada módulo sin los emuladores del otro), `make test` (incluye `make test-modulos`: 24 misiones de prerrequisitos y 2 de contenedores, cada una con su módulo) y las 62 e2e en Chrome.
- **Hallazgo:** al recargar, el service worker servía `worker.js` sin la query `?m=` y el worker se quedaba sin módulo. Ahora el módulo va en el nombre del worker.
- **El ahorro inicial es modesto** (−140 a −160 KB por módulo): el shell y el cargador de misiones son la base fija de todos los módulos. Lo que se gana es que el tamaño ya no crece con cada fase ni con cada misión.

## Fase 2a: qué se entregó
- **29 misiones de Prerrequisitos** (P-001…P-013, P-020…P-026, P-030…P-035, P-040…P-042), cada una con solución correcta e incorrecta:
  - 24 en los tres modos (emulado, Codespaces, local).
  - 5 solo reales, como fija la matriz (P-011 systemd, P-012 namespaces/cgroups, P-024 interfaces y rutas, P-025 TLS, P-026 nftables).
- **Shell emulado** (`internal/emu/shell`): bash acotado (tuberías, redirecciones, variables, `$(...)`, `if/for/while/case`, funciones, heredocs, `set -euo pipefail`) sobre un FS con permisos y propietarios; coreutils, `sed`, usuarios y `sudo`, procesos, `apt` simulado, red simulada (`curl`, `dig`, `ss`, `nc`). Prompt secundario para órdenes de varias líneas.
- **Git emulado** (`internal/emu/git`) con hashes de blob y árbol idénticos a Git, fusión de tres vías con conflictos, rebase, remotos locales.
- **jq emulado** (`internal/emu/jq`) y validación de YAML/JSON con límites (anclas acotadas).
- **Taller real**: imagen local, `forja shell`, siembra por tar, repositorios Git declarativos, servicios auxiliares (nginx en `forja-red`), límites de recursos, capacidad `NET_ADMIN` opcional.
- **10 sondas nuevas** `taller.*` (archivo, usuario, grupo, procesos, entorno, git, puertos, resolución, certificado, red, cortafuegos).
- **Sitio**: aviso de licencias de terceros (`LICENCIAS-TERCEROS.txt`).

## Criterios de salida de la fase 2a (resultado real en CI, commit `e1ca9b3`)
| Criterio | Resultado | Evidencia |
|---|---|---|
| Correcta pasa / incorrecta falla, **emulado** | ✓ 26 misiones (24 nuevas) × 2 | Go `TestSolucionesEnEmulador`; Playwright `misiones.spec.ts`: 60/60 pruebas e2e |
| Correcta pasa / incorrecta falla, **local** | ✓ 31 misiones (29 nuevas) × 2 | `real.yml` › modo local: «Todas las misiones reales: correcta pasa, incorrecta falla.» (Docker 28.0.4, Ubuntu 24.04) |
| Correcta pasa / incorrecta falla, **Codespaces** | ✓ | `real.yml` › mismo devcontainer en Actions: «Todas las misiones reales: correcta pasa, incorrecta falla.» y golden igual. **Prueba manual en un Codespace real: superada** (la hiciste el 2026-12-28) |
| Emulador = salida real | ✓ 24 misiones del taller | `TestEmuladorIgualQueReal` (46 golden nuevos; 48 en total en `test/golden/`); git comparado además con git 2.43 (`TestHashesIgualQueGitReal`) y jq con jq 1.7 (`TestIgualQueJqReal`, 48 filtros) |
| Presupuestos | ✓ con poco margen | WASM 2365,6 KB (máx. 2560); JS+CSS 97,7 KB; carga total 2497,7 KB (máx. 3277); texto 0,9 s; **terminal 11,3 s (máx. 12)**; caché 0,8 s; motor 8,9 MB |
| Recursos reales medidos | ✓ | taller en reposo < 1 MiB de 512 MiB; servicio web 4,7 MiB de 64 MiB |
| Seguridad | ✓ | T16 y T17 nuevas; T6 y T9 ampliadas al taller ([modelo de amenazas](MODELO-AMENAZAS.md)) |
| Fuzz | ✓ | 10 objetivos (nuevos: `FuzzShell`, `FuzzJq`). El fuzzing encontró un pánico del intérprete con `()0` (función sin nombre), corregido |

## Hallazgos de la fase 2a
- **Fidelidad**: el primer golden de las 29 misiones coincidió con el emulador sin cambios; los fallos encontrados vinieron de pruebas e2e (heredoc tecleado línea a línea, acentos en Playwright) y de Windows (finales de línea CRLF: ahora `.gitattributes` fuerza LF).
- **Docker real**: `ip route add` sobre una interfaz apagada falla con «Device for nexthop is not up»; ahora figura en los errores comunes de P-024.
- **Error de fidelidad reportado por el usuario (2026-12-27)**: con `docker run -d nginx:1.30-alpine -p 8080:80 --name forja-web` (opciones después de la imagen), el emulador dejaba el contenedor `Up` con un nombre aleatorio. En Docker real esas opciones son el comando del contenedor, que termina con código 2. Ahora el contenedor termina según su comando, con los valores reales capturados en `test/golden/docker-comandos/`. Cuando falta el contenedor, el informe remite a `docker ps -a`, y la pista 2 de docker-001 avisa de que las opciones van antes de la imagen.
- **Presupuesto WASM**: el emulador creció de 1,7 a 2,4 MB gzip. Sin inlining se recuperó un 12 %, pero la terminal tarda 11,3 s a 2 Mbps (máximo 12). **La fase 2b no cabe sin recortar o dividir el motor** (ver pendientes).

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
| Correcta pasa / incorrecta falla, modo **Codespaces** | ✓ | `real.yml` › mismo devcontainer en Actions (Docker 29.10.2, kind v0.33.0). Prueba manual en un Codespace real superada el 2026-12-28 ([lista](CODESPACES.md)) |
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
- Borrar las ramas `fase-1`, `fase-2` y `tmp-digests` si siguen ahí (desde esta sesión no se pueden borrar).

**Siguiente en la 2b:** jefe X-001, árbol de habilidades, insignias, repaso SM-2 y prueba de ubicación (`PLAN.md`, entregables 2 a 6).

**Técnico:**
- Matriz: 194 conceptos; 32 construidos (29 de la 2a y 3 de la fase 1), según `docs/MATRIZ-COBERTURA.md`.
- Paquetes de la imagen del taller sin versión fija (se acepta en el modelo de amenazas §4).
- Pruebas reales en macOS y Windows/WSL2: solo manuales.
- Amenazas sin cubrir todavía: T4 (política de manifiestos), T12 (releases firmadas), T13 (aviso de puerto público).

## Limitaciones conocidas
- En esta sesión no hay daemon de Docker ni acceso a registros: todo lo real se prueba en GitHub Actions.
- El proxy de la sesión bloquea la descarga de artefactos de Actions; por eso `real.yml` vuelca el golden en el log.
