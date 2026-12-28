# Forja — Arquitectura (v1, aprobada el 2026-12-24; actualizada al cerrar la fase 1)

> "Forja" es un **nombre de trabajo**. Antes de publicar hay que verificar que el
> nombre esté libre en GitHub, npm y como dominio.
> Fecha: 2026-12-23. Las versiones y cuotas citadas se verificaron ese día (ver §10).

## 1. Decisiones de partida (aprobadas)

| # | Decisión | Origen |
|---|----------|--------|
| D1 | Gratuito, open source, **Apache-2.0** | Usuario |
| D2 | Costo de servidores cero: sitio estático en GitHub Pages; los modos reales corren en la máquina o el Codespace del jugador | Usuario |
| D3 | El emulador cubre los niveles 0–2 completos y solo algunas misiones de 3–4. Lo que no se puede emular con fidelidad queda como **solo modo real** | Pregunta 1 |
| D4 | Modo real local: objetivo de 8 GB de RAM y 4 núcleos. Web: 4 GB y unos 2 Mbps | Pregunta 2 |
| D5 | **OpenTofu** viene incluido. Terraform es opcional y lo instala el jugador. Las misiones se escriben compatibles con ambos. HCP Terraform queda como teoría (pendiente) | Pregunta 3 |
| D6 | Las misiones de terceros entran **solo por PR**. El juego no carga contenido remoto mientras corre | Pregunta 4 |
| D7 | Las pruebas de los modos reales corren en GitHub Actions, sobre un repositorio del usuario | Pregunta 5 |

## 2. Cambios que propongo frente a tu arquitectura

| Propuesta original | Cambio | Por qué |
|---|---|---|
| Motor Go → CLI + WASM | **Se mantiene.** | Medí un prototipo con Go 1.27.5 `js/wasm` (YAML + JSON + regexp + puente JS): **5.98 MB sin comprimir, 1.61 MB gzip-9, 1.18 MB brotli-11**, arranque en 62 ms (Node 22). Un Go mínimo ya pesa 575 KB en gzip. Cabe en el presupuesto, pero con poco margen (ver §8). TinyGo v0.45.0 queda como optimización a medir en la fase 1, no como base: su soporte de `reflect` limita las bibliotecas de YAML/HCL. |
| Clúster con k3d por defecto (mi recomendación anterior) | **kind por defecto; k3d como modo ligero opcional.** | kind levanta Kubernetes upstream con kubeadm: pods estáticos en `/etc/kubernetes/manifests`, etcd, kubelet bajo systemd. Eso es justo lo que evalúan CKA y CKS (troubleshooting 30 %, etcd, auditoría, seccomp). k3s cambia etcd por kine/SQLite y no usa pods estáticos, así que los escenarios de "rompe el plano de control" no serían fieles. kind v0.33.0 publica `kindest/node:v1.37.0` con digest, la misma versión menor que usan los exámenes. |
| Validar estado | **Las sondas son una lista cerrada de comandos de solo lectura** (`kubectl get -o json`, `docker inspect`, `tofu show -json`, `ansible-inventory --list`), con argv fijo y sin shell. | El emulador produce **el mismo JSON** que esas herramientas. Así una misma validación sirve en los tres modos, y el emulador se puede comparar byte a byte (normalizado) contra la herramienta real. |
| Servidor local para el modo real | **Se mantiene, con una API cerrada de 6 operaciones** (§5.4). | No existe ningún endpoint que ejecute comandos: el jugador escribe los comandos en su propia terminal. |
| Ansible en Windows | **Solo WSL2.** | Ansible no corre como nodo de control nativo en Windows. Corre bajo WSL, pero la propia documentación de Ansible dice que WSL no está soportado para producción ([fuente](https://docs.ansible.com/projects/ansible-core/2.18/os_guide/intro_windows.html)). Se avisa en `forja doctor`. |

## 3. Vista general

```mermaid
flowchart LR
  subgraph Navegador
    UI[UI TypeScript + xterm.js]
    W[Web Worker]
    E[motor.wasm<br/>misiones · checks · emulador]
    DB[(IndexedDB<br/>progreso)]
    UI <--> W <--> E
    UI <--> DB
  end
  subgraph "Máquina del jugador o Codespace"
    CLI[forja CLI<br/>mismo motor Go]
    SRV[forja ui<br/>127.0.0.1 + token]
    T[Terminal del jugador]
    D[(Docker daemon)]
    K[kind 'forja'<br/>kubeconfig propio]
  end
  Pages[GitHub Pages<br/>sitio estático] --> UI
  T -->|docker / kubectl / tofu / ansible| D & K
  CLI -->|sondas de solo lectura<br/>argv fijo| D & K
  SRV --> CLI
  UI -. modo real, opcional .-> SRV
```

## 4. Componentes

### 4.1 Motor (Go, un solo código para nativo y WASM)

| Paquete | Responsabilidad | Corre en |
|---|---|---|
| `internal/mission` | Carga **estricta** de YAML (campos desconocidos = error), validación contra `mission.schema.json` y límites de tamaño (misión ≤ 64 KiB, Markdown ≤ 64 KiB, manifiesto ≤ 32 KiB) | ambos |
| `internal/check` | Motor de **aserciones declarativas** sobre JSON: rutas tipo `a.b["k"][0]`, `[*]`, operadores `existe · igual · distinto · coincide (RE2) · mayor_igual · menor_igual · contiene · cuenta`. Sin `eval` ni plantillas. RE2 tiene tiempo lineal, así que no hay ReDoS | ambos |
| `internal/state` | Modelos normalizados: contenedores, imágenes, redes, volúmenes, objetos K8s, estado de OpenTofu, inventario Ansible | ambos |
| `internal/emu/*` | Emuladores: `shell` (intérprete de bash acotado sobre `mvdan.cc/sh/v3/syntax`; desde la fase 2a), `vfs` (sistema de archivos con permisos), `jq`, `docker`, `kube` (API server en memoria + controladores simulados con reloj discreto), `git`, `tofu` (HCL con `hashicorp/hcl/v2`, proveedores `local`/`random`/`null` simulados), `ansible` (solo nivel 1) | WASM y pruebas nativas |
| `internal/probe` | Sondas reales: una lista cerrada en el código. La misión solo elige la sonda por nombre y pasa parámetros validados (nombres DNS-1123, namespaces con prefijo `forja-`) | nativo |
| `internal/scenario` | Preparar, reiniciar y limpiar escenarios reales a partir de datos declarativos (manifiestos validados por política, §4.5) | nativo |
| `internal/cluster` | Driver de kind (y k3d más adelante): crea el clúster `forja` con `--kubeconfig` propio en `$XDG_STATE_HOME/forja/kubeconfig`, nunca toca `~/.kube/config`, y verifica la identidad del clúster antes de cada operación | nativo |
| `internal/server` | HTTP en 127.0.0.1 (§5.4) | nativo |
| `internal/progress` | Formato de progreso versionado, import/export y repaso espaciado (SM-2) | ambos |
| `internal/limits` | Buffers circulares, presupuestos de pasos y bytes, `context` con timeout | ambos |

### 4.2 Interfaz web (TypeScript)

- **xterm.js** (`@xterm/xterm` 6.0.0, MIT). El motor corre en un **Web Worker**, así que un cuelgue no bloquea la UI y el worker se puede terminar.
- UI sin framework pesado. Preact (MIT) solo si el presupuesto de tamaño lo permite: se mide y se decide en la fase 1.
- El texto de la misión, las pistas y el árbol se renderizan en HTML semántico fuera de la terminal (accesibilidad). La terminal activa `screenReaderMode`.
- El Markdown de las misiones pasa por un renderizador **sin HTML crudo**. Solo se permiten enlaces `https:` y las imágenes salen del propio sitio.
- i18n: claves en JSON por idioma y `Intl.PluralRules`. Contenido por idioma: `es.md`, y en el futuro `en.md`.
- Funciona sin conexión: Service Worker con caché versionada por contenido. Se registra **después** de cargar el motor, para no competir por el ancho de banda en la primera visita. Instalable como PWA.
- `misiones.json` (generado por `cmd/forja-catalogo`) permite mostrar el texto de la misión antes de que termine de cargar el WASM: 0,9 s a 2 Mbps, medido en E2E.

### 4.3 CLI `forja` (modos reales)

```
forja doctor              # requisitos: versiones, cgroup v2, RAM/CPU/disco libres, colisiones de nombres
forja env                 # imprime export KUBECONFIG=...; el jugador decide si lo evalúa
forja list | show <id>    # misiones y enunciado en la terminal
forja start <id>          # prepara el escenario (crea el clúster si hace falta)
forja check [<id>]        # valida el ESTADO y muestra qué aserción falló
forja hint [<id>]         # pista graduada siguiente
forja reset <id>          # vuelve al estado inicial de la misión
forja clean [--all]       # borra SOLO lo que es de Forja (lista primero, pide confirmación)
forja ui                  # servidor local + abre el navegador
forja codespace           # consumo estimado y cómo detener o borrar el Codespace
forja export|import       # progreso
```

### 4.4 Modos de juego

| | Emulado (web) | Codespaces | Local |
|---|---|---|---|
| Dónde corre | Navegador, sin backend | Codespace del jugador (su cuota) | Linux, macOS, Windows+WSL2 |
| Herramientas | Emuladas | Reales, versiones fijadas en el devcontainer | Reales, las instala el jugador; `doctor` verifica versiones |
| Validación | Sondas emuladas → mismo JSON | Sondas reales | Sondas reales |
| UI | Sitio | `forja ui` (puerto privado) o CLI | `forja ui` o CLI |

**Codespaces** (verificado en la documentación de GitHub):

- Las cuentas personales Free tienen **120 core-hours y 15 GB-mes** al mes; Pro tiene 180 y 20 ([fuente](https://docs.github.com/en/billing/concepts/product-billing/github-codespaces)). Con una máquina de 2 núcleos son unas 60 horas al mes.
- Los puertos son **privados por defecto** y se publican como `https://CODESPACENAME-PORT.app.github.dev` ([fuente](https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace)).
- `forja codespace` y el README explican cuánto se consume, y cómo detener y borrar el Codespace con `gh codespace stop` / `gh codespace delete` o desde github.com/codespaces.
- El devcontainer usa la feature `docker-in-docker` con versión fijada y `hostRequirements` de 2 CPU y 8 GB.

### 4.5 Escenarios reales: límites y propiedad

- **Kubernetes**
  - Todo vive en el clúster kind `forja`, con su kubeconfig propio. Antes de cada operación se exige que el contexto sea `kind-forja`, que el servidor sea `https://127.0.0.1:<puerto>` y que exista el contenedor `forja-control-plane` con la etiqueta de kind. Si algo no coincide, se aborta.
  - Las misiones usan namespaces `forja-*` con Pod Security Admission `baseline` o `restricted` según la misión.
- **Docker**
  - Todo lo que crea Forja lleva la etiqueta `io.github.mapinedad.forja.mision=<id>` (en Kubernetes, `forja.mapinedad.github.io/mision`; se usan dominios que el proyecto controla). Los nombres que crea el jugador están declarados en la misión, con prefijo `forja-`.
  - `clean` solo borra lo que tiene la etiqueta, **o** lo que tiene un nombre declarado y se creó después de `forja start`.
  - Nunca se usa `docker system prune`.
- **Política de manifiestos de misión** (validador en CI y otra vez en `start`):
  - Prohibido: `privileged`, `hostPath`, `hostNetwork`, `hostPID`, `hostIPC`, capacidades añadidas, imágenes sin digest o fuera de la lista permitida.
  - Excepción: las misiones de CKS que lo necesiten declaran `requiere_privilegios: true`. Eso exige la aprobación de CODEOWNERS y muestra una advertencia explícita al jugador.
- **OpenTofu**: proveedores locales (`local`, `random`, `null`, `tls`), el proveedor Docker y el proveedor Kubernetes contra el clúster `forja`. Backend remoto con bloqueo: el backend `pg` contra un Postgres desechable. Proveedores fijados en `.terraform.lock.hcl` y espejo local para jugar sin conexión.
- **Ansible**: los nodos administrados son contenedores desechables construidos desde un Dockerfile propio (`images/ansible-target`: Debian slim + OpenSSH + Python). Llevan límites de CPU y RAM, red dedicada `forja-ansible` y se destruyen en `reset`.
- Cada misión declara `requisitos: {cpu, ram_mb, disco_mb, herramientas}`. `doctor` y `start` los comprueban antes de crear nada.

## 5. Contratos clave

### 5.1 Formato de misión (ejemplo; el esquema definitivo se escribe en la fase 1)

```yaml
apiVersion: forja/v1alpha1
kind: Mision
id: docker-001-primer-contenedor
ruta: docker
nivel: 1
titulo: Tu primer contenedor web
conceptos: [D-002, D-004]
prerequisitos: [prereq-001-terminal]
modos: [emulado, codespaces, local]
requisitos: { cpu: 1, ram_mb: 512, disco_mb: 300, herramientas: [docker] }
imagenes:
  - ref: "<imagen>@sha256:<digest>"    # se fija y verifica en la fase 1
escenario:
  limpiar: { contenedores: [forja-web] }
validacion:
  - sonda: docker.contenedor
    nombre: forja-web
    afirmar:
      - { ruta: "State.Running", igual: true }
      - { ruta: 'HostConfig.PortBindings["80/tcp"][0].HostPort', igual: "8080" }
pistas: [ "...", "...", "..." ]          # graduadas
errores_comunes: [ ... ]
pruebas:                                  # obligatorio: lo ejecuta la CI
  correcta:   solucion/correcta.sh
  incorrecta: solucion/incorrecta.sh
```

Los `.sh` de `pruebas` **solo los ejecuta la CI**, nunca el juego. En el modo emulado, la CI reproduce los mismos comandos dentro del emulador.

### 5.2 Validación por estado
La validación nunca compara el texto del comando. `docker run -p 8080:80 --name forja-web …` y su equivalente con `docker create` + `docker start` pasan igual, porque las dos dejan el mismo estado.

### 5.3 Emulador frente a la realidad
- La CI real ejecuta secuencias de comandos contra kind y Docker y guarda los resultados `-o json` y las tablas de `kubectl get`.
- Antes de comparar, los normaliza: quita `uid`, `resourceVersion`, `creationTimestamp`, IDs y puertos efímeros.
- Esos resultados son los **golden**. Las pruebas del emulador reproducen las mismas secuencias y comparan contra ellos.
- Un job semanal regenera los golden con las versiones fijadas para detectar deriva.

### 5.4 Servidor local (`forja ui`)
- `net.Listen("tcp", "127.0.0.1:0")`: solo loopback y puerto aleatorio.
- **Token** de sesión de 32 bytes de `crypto/rand`. Se pasa en el *fragmento* de la URL que abre la CLI (`#t=…`), así no viaja en logs ni en `Referer`. Se envía en el header `Authorization: Bearer`, **nunca en una cookie**, y por eso no hay CSRF.
- `Host` debe ser exactamente `127.0.0.1:<puerto>` o `localhost:<puerto>`. Esto bloquea el DNS rebinding.
- `Origin` debe coincidir exactamente con la página servida por el propio servidor. En Codespaces se añade además `https://${CODESPACE_NAME}-${PUERTO}.${GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN}`: los nombres de esas variables se verifican en la fase 1.
- No hay CORS para orígenes externos.
- **API cerrada (8 rutas, `internal/server.Rutas`):** `GET /api/misiones`, `GET /api/misiones/{id}`, `POST /api/misiones/{id}/start`, `POST /api/misiones/{id}/check`, `POST /api/misiones/{id}/reset`, `POST /api/misiones/{id}/pista`, `GET /api/progreso`, `PUT /api/progreso`. No existe ningún endpoint para ejecutar comandos. (La propuesta inicial tenía 6; se añadieron ver misión y pista para que la UI funcione igual en los tres modos.)
- Límites: cuerpo ≤ 256 KiB; timeouts de lectura, escritura y ociosidad; una operación de escenario a la vez (mutex) con cancelación.

## 6. Pedagogía y juego

- **Estructura de cada misión:** caso real → concepto breve → reto → validación → pistas graduadas (3 niveles; la última es casi la solución) → solución explicada (el porqué) → errores comunes.
- **Rompe y arregla:** el escenario se prepara roto (por ejemplo, una imagen con tag inexistente o un pod estático del scheduler mal configurado). La validación comprueba que el estado quedó sano.
- **Jefes:** uno por nivel e integran varias rutas (ver la matriz, ruta `proyectos`).
- **XP e insignias:** las insignias se ganan por competencia, no por tiempo de juego. **Sin rachas que castiguen** perderlas: se evitan los patrones de aversión a la pérdida.
- **Árbol de habilidades:** es el grafo de `prerequisitos` de `curriculum/matriz.yaml`, un solo origen de datos.
- **Repaso espaciado:** SM-2 sobre micro-retos de 1 a 2 minutos en el emulador.
- **Prueba de ubicación:** adaptativa sobre el árbol. Mezcla preguntas con micro-retos prácticos y desbloquea los nodos que la persona ya domina.

## 7. Seguridad y estabilidad
Ver [`MODELO-AMENAZAS.md`](MODELO-AMENAZAS.md). Resumen de las garantías estructurales:

1. El emulador no tiene ninguna ruta de código que llegue a `os/exec`. Ese paquete ni siquiera se compila en el binario WASM, y la CI lo verifica con `go list -deps`.
2. Las misiones son datos: no hay plantillas ejecutables ni campos de shell.
3. El servidor no ofrece ejecución de comandos.
4. Nada se borra sin pruebas de que pertenece a Forja.

## 8. Presupuestos medibles (la CI falla si se exceden)

| Métrica | Presupuesto | Línea base medida |
|---|---|---|
| Cada módulo `forja-<módulo>.wasm`, gzip-9 (D22) | ≤ 2.5 MB | prereq 2,21 MB y contenedores 2,19 MB (fase 2b; el motor único de la 2a pesaba 2,35 MB) |
| JS + CSS inicial gzip | ≤ 300 KB | 97 KB |
| Carga total, primera visita, gzip: la aplicación más el módulo más pesado con su paquete de misiones | ≤ 3.2 MB | 2,38 MB |
| Texto de la misión visible a 2 Mbps (Playwright; servidor limitado a 256 KB/s para todo el tráfico, Worker incluido) | ≤ 2 s | 0,88 s |
| Terminal interactiva, primera visita a 2 Mbps | ≤ 12 s | 10,8 s (fase 2b) |
| Terminal interactiva, visita en caché | ≤ 1.5 s | 0,83 s (fase 2b) |
| Memoria del motor tras 10 000 comandos (Go `runtime.MemStats` dentro del WASM) | `Sys` ≤ 150 MB; `HeapAlloc` sin crecer > 10 % entre los comandos 5 000 y 10 000 | Sys 8,6 MB; heap 0,3 → 0,4 MB |
| Memoria de `forja ui` tras 30 000 peticiones (Go `MemStats`, `TestEstresMemoria`) | `Sys` ≤ 100 MB; heap sin crecer > 10 % | Sys 21,9 MB; heap 0,6 → 0,2 MB |
| Salida retenida por comando en el emulador | ≤ 1 MiB (buffer circular) | — |

GitHub Pages no permite configurar la compresión: el presupuesto se mide contra gzip, que es el peor caso.

**Un WASM por módulo (D22, fase 2b).** El mismo código se compila con etiquetas de build: `forja_prereq` (shell, Git y jq) y `forja_contenedores` (shell, Docker y Kubernetes). Cada fase futura añade su módulo sin engordar los demás.
- **Qué módulo usa cada misión** lo deduce `Mision.Modulo()` de lo que observa y prepara. Una misión que mezcle el taller con Docker o Kubernetes se rechaza hasta que exista un módulo con ambos.
- **Las misiones no van incrustadas.** `forja-catalogo` publica `misiones.json`, con el texto, el módulo y un índice de XP y pistas, y un `misiones-<módulo>.json` por módulo con sus `mision.yaml` y `es.md`.
- **Carga en el navegador.** El worker recibe el módulo como nombre (`new Worker(url, {name})`). Descarga su WASM y su paquete, y llama a `cargar`, que valida las misiones con el mismo cargador estricto y el índice.
- **Progreso.** Se valida con el índice de todas las misiones, así que un módulo no pierde lo ganado en otro.
- **Caché.** El service worker precarga la aplicación y el primer módulo usado; los demás se guardan al usarse.

## 9. Estructura del repositorio

```
forja/
├── CLAUDE.md                      # instrucciones para retomar sesiones
├── README.md  CONTRIBUTING.md  SECURITY.md  CODE_OF_CONDUCT.md
├── LICENSE (Apache-2.0)  NOTICE  THIRD_PARTY_LICENSES.md (generado)
├── Makefile                       # make test | test-real | budgets | matriz
├── go.mod  go.sum
├── cmd/
│   ├── forja/                     # CLI + servidor local
│   └── forja-wasm/                # entrada js/wasm
├── internal/
│   ├── mission/  check/  state/  probe/  scenario/  cluster/
│   ├── server/  progress/  limits/
│   └── emu/ shell/ vfs/ jq/ docker/ kube/ git/ tofu/ ansible/
├── missions/
│   ├── schema/mission.schema.json
│   ├── policy/                    # lista de imágenes permitidas y reglas de manifiestos
│   └── <ruta>/<id>/
│       ├── mision.yaml  es.md
│       ├── escenario/             # manifiestos (validados)
│       ├── solucion/correcta.sh  solucion/incorrecta.sh   # solo CI
│       └── golden/                # salidas reales normalizadas
├── curriculum/
│   ├── examenes.yaml              # competencias oficiales (parafraseadas, con fuente)
│   └── matriz.yaml                # FUENTE ÚNICA: conceptos ↔ misiones ↔ exámenes
├── web/
│   ├── src/ terminal/ ui/ worker/ i18n/ storage/
│   ├── tests/e2e/                 # Playwright
│   └── package.json  package-lock.json
├── images/ansible-target/  images/git-server/   # Dockerfiles propios, bases por digest
├── deploy/kind/forja.yaml         # config del clúster (imagen por digest)
├── .devcontainer/devcontainer.json
├── test/ integration/  stress/  golden/
├── tools/matriz.py                # genera y verifica docs/MATRIZ-COBERTURA.md
├── docs/
│   ├── ARQUITECTURA.md  MODELO-AMENAZAS.md  MATRIZ-COBERTURA.md
│   ├── PLAN.md  ESTADO.md  GUIA-MISIONES.md  EMULADOR.md (qué emula y qué no)
│   └── adr/
└── .github/
    ├── workflows/ ci.yml  real.yml  pages.yml  security.yml  release.yml  golden-semanal.yml
    ├── dependabot.yml  CODEOWNERS
    └── ISSUE_TEMPLATE/  PULL_REQUEST_TEMPLATE.md
```

## 10. Versiones fijadas (verificadas el 2026-12-23)

| Componente | Versión | Fuente o nota |
|---|---|---|
| Kubernetes del clúster | **1.37.0** (`kindest/node:v1.37.0@sha256:a1ed56cf…580ae5`) | Los exámenes CKA, CKAD y CKS se basan en v1.37 (páginas de LF). Upstream ya publicó 1.38.0 el 2026-12-16; se sube cuando cambien los exámenes |
| kind | v0.33.0 | tag de GitHub + notas de versión |
| k3d (modo ligero, más adelante) | v5.9.0 con `rancher/k3s:v1.37.4-k3s1` | tags de GitHub. La versión de k3s se fija a mano porque k3d trae otra por defecto |
| Helm | v4.3.3 | Helm 3 recibe parches de seguridad solo hasta febrero de 2027 ([fuente](https://helm.sh/blog/helm-v3-end-of-life)) |
| OpenTofu | v1.13.13 | tag de GitHub |
| Terraform (opcional) | v1.17.3, BSL 1.1 | El examen Associate 004 evalúa Terraform **1.12** |
| ansible-core | 2.22.1 | PyPI |
| Docker Compose | v5.8.1 | tag de GitHub |
| Gateway API (CRDs) | v1.7.1 | tag de GitHub |
| Flux / Argo CD | v2.10.2 / v3.6.7 | tags de GitHub |
| xterm.js | `@xterm/xterm` 6.0.0 | npm |
| Go | 1.27.5 | toolchain de este entorno; se fija con la directiva `toolchain` |

## 11. Licencias de lo que se distribuye
- **Binario y WASM:** Go stdlib (BSD-3), go-yaml (MIT/Apache-2.0) y `hashicorp/hcl/v2` (MPL-2.0). MPL es copyleft por archivo: hay que incluir el aviso y el enlace al código fuente, sin modificar sus archivos.
- **Web:** xterm.js (MIT). Las demás dependencias se revisan en la fase 1 con `go-licenses` y `license-checker`, que se ejecutan en la CI y bloquean GPL o AGPL en lo distribuido.
- **No se redistribuyen:** imágenes de contenedores (se descargan fijadas por digest desde el origen), ni ansible-core (GPL-3.0; se invoca como CLI y lo instala pip en el devcontainer, sin enlazarlo), ni Terraform (BSL; lo instala el usuario).
- **Contenido educativo:** Apache-2.0, igual que el código, con DCO (`Signed-off-by`). La alternativa es CC BY 4.0 para los textos; la decides tú.
- Las competencias de los exámenes se **parafrasean** en español, citando el temario de CNCF (CC BY 4.0) y la página de HashiCorp.
