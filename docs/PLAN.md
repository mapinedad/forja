# Forja — Plan por fases

Reglas de cada fase:

- Termina **ejecutable, probada y documentada**: `docs/ESTADO.md` se actualiza y se muestra la salida real de las pruebas.
- Hace falta tu aprobación antes de empezar la siguiente.
- Ningún concepto se marca como cubierto sin su misión y sin la pareja de pruebas correcta/incorrecta en la CI, en cada modo que soporte.

## Fase 0: Diseño ✓ (aprobada el 2026-12-24)
Arquitectura, modelo de amenazas, matriz de cobertura (194 conceptos, 113 competencias de examen mapeadas) y este plan.
**Salida:** tu aprobación.

## Fase 1: Corte vertical (una misión de Docker y una de Kubernetes, en los tres modos) ✓ terminada, pendiente de aprobación

### Entregables
1. **Repositorio:**
   - Licencia Apache-2.0, NOTICE, borradores de README, CONTRIBUTING (DCO), SECURITY y código de conducta (Contributor Covenant; la versión se verifica al incluirlo).
   - CODEOWNERS, Dependabot, Makefile.
   - Toolchain fijada: Go 1.27.x y Node LTS vigente (se verifica).
2. **Motor:**
   - `mission`: esquema `forja/v1alpha1` + JSON Schema, decodificación estricta y límites.
   - `check`: motor de rutas y operadores.
   - `limits`: buffers circulares, presupuestos y timeouts.
   - Puerto a Go de `tools/matriz.py` (`cmd/forja-matriz`).
3. **Emulador mínimo** (documentado en `docs/EMULADOR.md`):
   - Tokenizador de shell y FS virtual con un editor simple de archivos (sustituidos en la fase 2a por el intérprete `internal/emu/shell`).
   - Docker: `run` (`-d`, `--name`, `-p`, `-e`), `ps [-a]`, `start`, `stop`, `rm [-f]`, `logs`, `inspect`.
   - kubectl: `create deployment`, `apply -f` (Namespace/Deployment), `get` (`deploy`/`rs`/`pods`, `-n`, `-o json|yaml|wide`), `scale`, `delete`, `rollout status`, `describe deployment` (simplificado).
   - Reloj discreto para simular el controlador Deployment → ReplicaSet → Pods.
4. **CLI para el modo real:**
   - Comandos: `doctor`, `env`, `list`, `show`, `start`, `check`, `hint`, `reset`, `clean`, `codespace`, `export`, `import`.
   - Driver de kind con kubeconfig propio y guardas de identidad.
   - Sondas `docker.contenedor` y `kube.objeto`.
5. **Servidor `forja ui`:** token, validación de Host/Origin, las 6 rutas y límites.
6. **Web:**
   - xterm.js con el motor en un Web Worker, panel de misión, pistas graduadas y solución explicada.
   - XP básica.
   - Progreso en IndexedDB con exportar e importar.
   - Español, Service Worker para uso sin conexión, CSP y una base de accesibilidad (auditoría con axe-core).
7. **Devcontainer** con versiones fijadas (feature `docker-in-docker`, kind, kubectl, Helm, OpenTofu, ansible-core) y `hostRequirements`.
8. **Misiones:**
   - `docker-001-primer-contenedor` (D-002, D-004).
   - `k8s-010-deployment` (K-006).
   - Cada una con caso real, concepto, reto, validación, 3 pistas, solución explicada, errores comunes, `correcta.sh`, `incorrecta.sh` y golden.
9. **CI (GitHub Actions):**
   - `ci.yml`: lint, unit, `-race`, fuzz corto, build WASM, presupuestos, `matriz --check`, licencias y enlaces.
   - `real.yml` (Ubuntu + Docker + kind): correcta/incorrecta, golden y la prueba de seguridad de `clean`.
   - E2E con Playwright en modo emulado: correcta/incorrecta, accesibilidad, red limitada y estrés de memoria.
   - `security.yml`: vulnerabilidades, secretos, SBOM.
   - `pages.yml`.
   - Actions fijadas por SHA. Las herramientas exactas de seguridad se verifican al configurarlas.
10. **Documentación:** `EMULADOR.md`, `GUIA-MISIONES.md` v0, `ESTADO.md`.

### Criterios de salida (todos con salida real mostrada)
- [x] `make test` en verde: unitarias, `-race` y fuzz (≥ 30 s por objetivo en PR, ≥ 10 min nocturno).
- [x] Las 2 misiones: la correcta **pasa** y la incorrecta **falla**:
  - **E:** Playwright.
  - **L:** Actions en Ubuntu con kind v0.33.0 y nodo v1.37.0.
  - **C:** el mismo devcontainer ejecutado en Actions con la CLI de devcontainers (aproximación automática) ✓, más **una prueba manual tuya en un Codespace real** con lista de verificación (pendiente).
- [x] Las salidas del emulador coinciden con las golden reales normalizadas.
- [x] Presupuestos de §8 de la arquitectura cumplidos. El build falla si se exceden.
- [x] Pruebas de seguridad de T1, T2, T3, T6, T7, T8 y T15 implementadas y en verde.
- [x] **macOS y Windows/WSL2:** build y pruebas unitarias del CLI en runners de esos sistemas. Las pruebas reales con Docker y kind **no** se automatizan allí: los runners alojados no lo permiten de forma fiable. Se documenta una lista de verificación manual. **Limitación declarada.**

## Fase 2: Prerrequisitos + sistemas de juego
Se entrega en dos partes, cada una con su aprobación (decisión del 2026-12-26):
- **2a:** ruta **Prerrequisitos** (P-001…P-042, 29 conceptos); emulador de shell ampliado, git emulado, jq y validación de YAML/JSON; taller real (contenedor propio) con sus sondas.
- **2b:** jefe N0 (X-001); árbol de habilidades (generado desde la matriz), insignias, repaso espaciado (SM-2) y prueba de ubicación v1.

### Fase 2b: entregables y criterios de salida
1. **Motor WASM por ruta** (hace sitio para la 2b y las fases siguientes; ver D22 en `ESTADO.md`).
   - El mismo código se compila con etiquetas de build: un módulo para Prerrequisitos (shell, git y jq) y otro para Docker y Kubernetes. Cada fase futura añade su ruta sin engordar las demás.
   - Las misiones dejan de ir incrustadas en el WASM. La web pasa al motor la definición de la misión al empezarla y el motor la valida con el mismo cargador estricto.
   - El navegador solo descarga el módulo de la misión que juegas, y el service worker lo guarda en caché.
   - Criterio: cada módulo cumple los presupuestos de §8 de la arquitectura, medidos en la CI, y `os/exec` no aparece en ninguno.
2. **Jefe X-001 «Tu primer día»**: una misión de varias validaciones que combina terminal, Git y YAML, en los modos E, C y L. Criterio: la solución correcta pasa y la incorrecta falla en los tres modos, y coincide con el golden real.
3. **Árbol de habilidades**: se genera desde `curriculum/matriz.yaml` (`make matriz` produce además un JSON para la web), con el estado por concepto: bloqueado, disponible o superado. Criterio: la web lo muestra, se navega con teclado y se comprueba con e2e y axe.
4. **Insignias**: reglas declarativas sobre el progreso (rutas completadas, misión sin pistas, jefe superado), evaluadas por el mismo código en el CLI y en la web. Criterio: hay pruebas unitarias de cada regla.
5. **Repaso espaciado (SM-2)**: implementado según la descripción publicada por SuperMemo, que se cita en el código. Cada misión superada entra en la cola de repaso. Criterio: pruebas contra los valores de la referencia; `forja repaso` y la web muestran lo que toca hoy.
6. **Prueba de ubicación v1**: preguntas cortas por ruta que marcan como «visto» lo que ya dominas, sin dar XP. Criterio: las preguntas son datos validados por esquema y se prueban con e2e.
- Además: la exportación y la importación del progreso conservan insignias y repasos (con pruebas de ida y vuelta), y `ESTADO.md` y `CLAUDE.md` quedan actualizados.

## Fase 3: Docker y Compose
- D-001…D-023 y C-001…C-003.
- Motor del modo "rompe y arregla".
- Emulador de `docker build` (capas y caché simuladas) y de Compose.

## Fase 4: Kubernetes, niveles 1 y 2 (núcleo de CKAD)
- K-001…K-033, más los jefes X-002 y X-003.
- Se verifica que las NetworkPolicies se apliquen en kind (nota de K-021).
- Se evalúa `cloud-provider-kind` para LoadBalancer.

## Fase 5: Helm
- H-001…H-009. Charts propios incluidos en el repositorio y registro OCI local.

## Fase 6: OpenTofu / Terraform
- T-001…T-024.
- Emulador HCL con `hashicorp/hcl/v2` (MPL-2.0).
- Espejo local de proveedores.
- La CI valida con OpenTofu y con Terraform.

## Fase 7: Ansible
- A-001…A-016. Imagen propia `ansible-target`. Se evalúa Molecule.

## Fase 8: CI/CD y GitOps
- G-001…G-010 y el jefe X-004.
- Servidor git local en el clúster (`images/git-server`).

## Fase 9: Observabilidad
- O-001…O-009. Presupuesto de RAM medido para Prometheus, Grafana y Loki.

## Fase 10: Kubernetes, niveles 3 y 4 (administración CKA)
- K-034…K-043 y el jefe X-005.
- **Decisión pendiente:** VMs locales para practicar kubeadm (K-041, K-042).

## Fase 11: Seguridad (CKS)
- S-001…S-025.
- **Decisiones pendientes:** Falco, gVisor, Cilium y AppArmor, según viabilidad medida.

## Fase 12: Proyectos integradores, master y publicación 1.0
- Jefes X-006 y X-007.
- Auditoría externa de accesibilidad y de seguridad (por voluntarios).
- Release firmada.

## Decisiones de la fase 0 (resueltas)
Repositorio `mapinedad/forja`; proxy de Go habilitado; Apache-2.0 para todo; nombre Forja.
