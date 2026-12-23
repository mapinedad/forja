# Forja — Modelo de amenazas (v1, antes del código)

Método: activos → fronteras de confianza → amenazas (STRIDE) → mitigaciones → verificación.
Cada mitigación tiene una prueba asociada. Si no tiene prueba, está marcada como **pendiente**.

## 1. Activos

| ID | Activo | Por qué importa |
|---|---|---|
| A1 | Host del jugador | El daemon de Docker equivale a root. Contiene credenciales de nube, claves SSH y kubeconfigs |
| A2 | Contextos y recursos de Kubernetes y Docker que ya tenía el jugador | Borrarlos o alterarlos es un daño real |
| A3 | Codespace y `GITHUB_TOKEN` | Cuota del jugador y acceso a su cuenta |
| A4 | Progreso del jugador | Datos personales; se quedan en su dispositivo |
| A5 | Integridad del sitio, de los binarios y de las misiones | Cadena de suministro hacia miles de máquinas |
| A6 | Disponibilidad del navegador y del host | Bloqueos o consumo desmedido de RAM, CPU o disco |

## 2. Fronteras de confianza

```
[Internet: otros sitios] --X--> [127.0.0.1: forja ui]          F1
[Sitio GitHub Pages] ---------> [Navegador: motor WASM]        F2
[Contribuidor externo] --PR---> [Repositorio / CI]             F3
[Misión (datos)] -------------> [Motor / escenario real]       F4
[forja CLI] ------------------> [Docker daemon / kind]         F5
[Dependencias e imágenes] ----> [Build / runtime]              F6
[Archivo de progreso importado] -> [Motor]                     F7
```

## 3. Amenazas y mitigaciones

| ID | Frontera | STRIDE | Amenaza | Mitigación | Verificación |
|---|---|---|---|---|---|
| T1 | F1 | S, E | Una página maliciosa llama a `forja ui` (CSRF o DNS rebinding) | Escucha solo en loopback. `Host` exacto, `Origin` exacto. Token Bearer de 32 bytes en header, nunca en cookie. Sin CORS para orígenes externos | Pruebas de integración: Host falso → 421/403; Origin ajeno → 403; sin token → 401; token incorrecto → 401 en tiempo constante (`subtle.ConstantTimeCompare`) |
| T2 | F1 | E | Ejecución remota de comandos a través de la API | **No existe** ningún endpoint de ejecución. Las 6 rutas son fijas y los IDs se validan con regex y contra el índice de misiones | Prueba que recorre el router y falla si aparece una ruta nueva sin revisión; fuzz de los parámetros |
| T3 | F4 | E | Una misión ejecuta código (campos shell, plantillas, YAML con tags) | Decodificación estricta, sin tags personalizados, sin motor de plantillas. Los scripts `solucion/*.sh` solo se usan en la CI | Fuzz del cargador; prueba que demuestra que el binario no lee ni ejecuta `solucion/` |
| T4 | F4 | E | Un manifiesto de misión crea workloads privilegiados para escapar al host | Política de manifiestos (sin privileged, hostPath ni host*; imágenes en lista permitida por digest). PSA `baseline`/`restricted` en los namespaces `forja-*`. La excepción `requiere_privilegios` pasa por CODEOWNERS y avisa al jugador | Validador en CI y en `start`; pruebas con manifiestos maliciosos que deben ser rechazados |
| T5 | F4 | I | Markdown de misión con XSS o enlaces de phishing | Renderizador sin HTML crudo. Solo enlaces `https:`; los de dominios externos se marcan. CSP en `<meta>`: `default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; object-src 'none'; base-uri 'none'` | E2E con un payload XSS conocido; prueba de que la CSP está presente |
| T6 | F5 | T, D | `reset` o `clean` borran recursos del jugador | Propiedad demostrable: etiqueta `io.forja.mision`, o nombre declarado + prefijo `forja-` + creado después de `start`. Kubeconfig propio y verificación de identidad del clúster. `clean` muestra la lista y pide confirmación | Integración en CI: se crean recursos "del usuario" sin etiqueta y se comprueba que sobreviven a `clean --all` |
| T7 | F5 | T | Un comando del juego apunta al clúster equivocado | Todas las llamadas llevan `--kubeconfig` y `--context` explícitos. Se aborta si el servidor no es loopback o si falta el nodo kind `forja-control-plane`. Nunca se escribe en `~/.kube/config` | Integración: un kubeconfig "ajeno" en `$KUBECONFIG` no recibe ningún cambio (se compara su hash) |
| T8 | F2, F7 | D | Entrada enorme, bucles o un emulador que se cuelga y bloquea la pestaña | Motor en Web Worker que se puede terminar. Límites: línea ≤ 8 KiB, archivo virtual ≤ 256 KiB, FS virtual ≤ 8 MiB, salida en buffer circular de 1 MiB, presupuesto de pasos por comando, timeout de 2 s → reinicio del worker | Fuzz y estrés con umbral de memoria (§8 de la arquitectura) |
| T9 | F5 | D | Un escenario real agota la RAM o la CPU del host | Requisitos declarados y comprobados antes de crear nada. `--memory` y `--cpus` en los contenedores de misión; `resources.limits` y `LimitRange` en los namespaces `forja-*`. Timeouts y cancelación (Ctrl+C) en toda operación | Integración: misión con requisitos imposibles → rechazada antes de crear recursos |
| T10 | F3 | T, E | Un PR malicioso roba secretos o envenena la CI | Workflows de PR con `pull_request` (nunca `pull_request_target`) y `permissions: contents: read`. Sin secretos en jobs de PR. Actions fijadas por SHA. CODEOWNERS y 1 aprobación en `missions/` y `.github/` | `zizmor` o `actionlint` en la CI (herramienta exacta a verificar en la fase 1) |
| T11 | F6 | T | Una dependencia o imagen comprometida | `go.sum`, `package-lock.json`, imágenes por digest, `toolchain` fijada. Dependabot. `govulncheck`, `npm audit`, escaneo de imágenes y de secretos, SBOM | Jobs de seguridad que bloquean con severidad alta o crítica |
| T12 | F6 | S, T | Binario de release falsificado | Checksums SHA-256, firma sin claves (Sigstore/cosign vía OIDC de GitHub) y atestación de procedencia de GitHub. El README explica cómo verificar | Job de release que verifica su propia firma antes de publicar |
| T13 | F1 | I | El puerto del Codespace queda público por error | La visibilidad privada es la predeterminada. Aun así la API exige el token. `forja codespace` advierte si detecta el puerto público. El CLI nunca lee, imprime ni registra `GITHUB_TOKEN` | Revisión de código y prueba de que el logger redacta variables `*TOKEN*` |
| T14 | F7 | T | Un archivo de progreso importado está manipulado | Esquema estricto, tamaño ≤ 1 MiB, sin HTML; los valores se recalculan al importar. No da privilegios: solo desbloquea contenido | Fuzz del importador |
| T15 | Todas | I | Telemetría o fuga de datos | No hay telemetría, cuentas ni peticiones a terceros. Fuentes tipográficas propias del sitio. La CSP bloquea `connect-src` externos | Prueba E2E que falla si hay peticiones de red a orígenes no permitidos |

## 4. Fuera de alcance (riesgos aceptados y documentados)

- **Host ya comprometido**, o un jugador que ejecuta comandos destructivos por su cuenta en su terminal. El juego enseña y advierte, pero no puede impedirlo.
- **Clickjacking en GitHub Pages:** Pages no permite enviar el header `frame-ancestors`, y esa directiva no funciona en `<meta>`. Se mitiga porque el sitio no tiene acciones sensibles: todo es local al navegador.
- **Las misiones de CKS con privilegios** (AppArmor, Falco, seccomp) son intrínsecamente más riesgosas. Llevan una advertencia y se recomienda hacerlas en Codespaces.
- **Mantenedor malicioso:** se mitiga con revisión obligatoria y protección de rama, pero no se elimina.

## 5. Verificación continua
- Fuzzing con Go native fuzzing (`testing.F`) sobre `shellparse`, el cargador de misiones, el motor de rutas de `check`, el importador de progreso y el parser de HCL del emulador. La CI corre un tiempo corto por cada objetivo; un job nocturno corre más.
- `go test -race` en todo el árbol.
- Estrés con umbral de memoria (web y servidor).
- Este documento se revisa en cada fase. Cualquier ruta nueva de la API o sonda nueva exige actualizar esta tabla.
