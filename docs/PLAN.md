# Forja — Plan por fases

Reglas de cada fase:

- Termina **ejecutable, probada y documentada**: `docs/ESTADO.md` se actualiza y se muestra la salida real de las pruebas.
- Hace falta tu aprobación antes de empezar la siguiente.
- Ningún concepto se marca como cubierto sin su misión y sin la pareja de pruebas correcta/incorrecta en la CI, en cada modo que soporte.

## Fase 0: Diseño (esta entrega)
Arquitectura, modelo de amenazas, matriz de cobertura (194 conceptos, 113 competencias de examen mapeadas) y este plan.
**Salida:** tu aprobación.

## Fase 1: Corte vertical (una misión de Docker y una de Kubernetes, en los tres modos)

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
   - `shellparse` y FS virtual con un editor simple de archivos.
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
- [ ] `make test` en verde: unitarias, `-race` y fuzz (≥ 30 s por objetivo en PR, ≥ 10 min nocturno).
- [ ] Las 2 misiones: la correcta **pasa** y la incorrecta **falla**:
  - **E:** Playwright.
  - **L:** Actions en Ubuntu con kind v0.33.0 y nodo v1.37.0.
  - **C:** el mismo devcontainer ejecutado en Actions con la CLI de devcontainers (aproximación automática), más **una prueba manual tuya en un Codespace real** con lista de verificación.
- [ ] Las salidas del emulador coinciden con las golden reales normalizadas.
- [ ] Presupuestos de §8 de la arquitectura cumplidos. El build falla si se exceden.
- [ ] Pruebas de seguridad de T1, T2, T3, T6, T7, T8 y T15 implementadas y en verde.
- [ ] **macOS y Windows/WSL2:** build y pruebas unitarias del CLI en runners de esos sistemas. Las pruebas reales con Docker y kind **no** se automatizan allí: los runners alojados no lo permiten de forma fiable. Se documenta una lista de verificación manual. **Limitación declarada.**

## Fase 2: Prerrequisitos + sistemas de juego
- Ruta **Prerrequisitos** (P-001…P-042, 29 conceptos) y el jefe N0 (X-001).
- Emulador de shell ampliado, git emulado y validador de YAML/JSON.
- Juego: árbol de habilidades (generado desde la matriz), insignias, repaso espaciado (SM-2) y prueba de ubicación v1.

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

## Decisiones que necesito de ti para arrancar la fase 1
1. **Repositorio:** `owner/repo` en tu GitHub donde pueda hacer push a ramas y leer Actions.
2. **Red de este entorno:** `proxy.golang.org` y `sum.golang.org` están bloqueados aquí (respuesta 403 del proxy). Sin ellos tengo que traer las dependencias de Go con `git` y `replace`, y se pierde la verificación contra la base de sumas de comprobación de Go. Recomiendo permitirlos en *Settings → Capabilities*. Las pruebas reales no corren aquí de todos modos (no hay daemon de Docker): corren en Actions.
3. **Licencia del contenido:** Apache-2.0 para todo (recomendado, más simple) o CC BY 4.0 para los textos.
4. **Nombre:** "Forja" u otro.
