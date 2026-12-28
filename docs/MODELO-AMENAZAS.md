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
| T1 | F1 | S, E | Una página maliciosa llama a `forja ui` (CSRF o DNS rebinding) | Escucha solo en loopback. `Host` exacto, `Origin` exacto (obligatorio en peticiones que modifican). Token Bearer de 32 bytes en header, nunca en cookie, comparado en tiempo constante. Sin CORS para orígenes externos | `internal/server` `TestSeguridad`: Host falso → 421; Origin ajeno o `null` → 403; POST sin Origin → 403; sin token o token incorrecto → 401; `TestEscucharSoloLoopback` |
| T2 | F1 | E | Ejecución remota de comandos a través de la API | **No existe** ningún endpoint de ejecución. Las 8 rutas son fijas (`internal/server.Rutas`: listar misiones, ver misión, start, check, reset, pista, leer y guardar progreso) y los IDs se validan con regex y contra el índice de misiones | `TestRutasCerradas` (falla si cambia el número de rutas o si responde `/api/exec` y similares), `FuzzServidor` |
| T3 | F4 | E, D | Una misión ejecuta código (campos shell, plantillas, YAML con tags) o agota la memoria con un YAML adversario | Validación estructural **antes** de decodificar (`internal/yamlseguro`: límites de nodos, profundidad y claves; sin anclas, alias, etiquetas ni claves duplicadas), luego decodificación estricta. Los YAML **del jugador** (sonda `taller.archivo`, `kubectl apply`) admiten anclas y alias porque se enseñan (P-041), pero los nodos se cuentan expandiendo los alias: un «billion laughs» supera el límite antes de decodificarse. Sin motor de plantillas. Los scripts `solucion/*.sh` solo se usan en la CI. **Hallazgo de la fase 1:** un `mision.yaml` de 60 KB con 12 000 claves agotaba la memoria de go-yaml (más de 700 MB); corregido | `FuzzParse`, `FuzzValidar`, `TestParseAdversarial`, `TestRechazaAdversarios`, `TestApplyAdversario`, `TestSolucionesNoEmbebidas`, `TestPaquetesSinSoluciones`, `TestCargarRechaza` |
| T4 | F4 | E | Un manifiesto de misión crea workloads privilegiados para escapar al host | Política de manifiestos (sin privileged, hostPath ni host*; imágenes en lista permitida por digest). PSA `baseline`/`restricted` en los namespaces `forja-*`. La excepción `requiere_privilegios` pasa por CODEOWNERS y avisa al jugador | Validador en CI y en `start`; pruebas con manifiestos maliciosos que deben ser rechazados |
| T5 | F4 | I | Markdown de misión con XSS o enlaces de phishing | Renderizador propio que construye el DOM con `textContent` (nunca `innerHTML`). Solo enlaces `https:`, con `rel=noopener noreferrer`. CSP: `default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'`. **`'unsafe-inline'` solo en estilos**: xterm.js inyecta `<style>` dinámicos. Se acepta porque no existe ninguna vía para inyectar HTML; los scripts siguen estrictos | Pruebas unitarias del renderizador (`web/tests/unit`); E2E que falla ante cualquier violación de CSP |
| T6 | F5 | T, D | `reset` o `clean` borran recursos del jugador | Propiedad demostrable: etiqueta `io.github.mapinedad.forja.mision` (Docker) o `forja.mapinedad.github.io/mision` (Kubernetes), o nombre declarado + prefijo `forja-` + creado después de `start`. Kubeconfig propio y verificación de identidad del clúster. `clean` muestra la lista y pide confirmación | `test/real/seguridad.sh` en CI (local y devcontainer): un `forja-web` ajeno bloquea `start` y sobrevive a `clean --all`; `usuario-db` sobrevive; `TestPlanNoBorraLoAjeno` |
| T7 | F5 | T | Un comando del juego apunta al clúster equivocado | Todas las llamadas llevan `--kubeconfig` y `--context` explícitos. Se aborta si el servidor no es loopback o si falta el nodo kind `forja-control-plane`. Nunca se escribe en `~/.kube/config` | `test/real/seguridad.sh`: el hash de un kubeconfig ajeno en `$KUBECONFIG` no cambia; `TestIdentidad` y `TestSondaSiempreUsaKubeconfigPropio` |
| T8 | F2, F7 | D | Entrada enorme, bucles o un emulador que se cuelga y bloquea la pestaña | Motor en Web Worker que se puede terminar. Límites: línea ≤ 8 KiB, archivo virtual ≤ 256 KiB, FS virtual ≤ 8 MiB, salida en buffer circular de 1 MiB, presupuesto de pasos por comando, timeout de 2 s → reinicio del worker | Fuzz y estrés con umbral de memoria (§8 de la arquitectura) |
| T9 | F5 | D | Un escenario real agota la RAM o la CPU del host | Requisitos declarados y comprobados antes de crear nada. `--memory` y `--cpus` en los contenedores de misión; `resources.limits` y `LimitRange` en los namespaces `forja-*`. Timeouts y cancelación (Ctrl+C) en toda operación | Integración: misión con requisitos imposibles → rechazada antes de crear recursos |
| T10 | F3 | T, E | Un PR malicioso roba secretos o envenena la CI | Workflows de PR con `pull_request` (nunca `pull_request_target`) y `permissions: contents: read`. Sin secretos en jobs de PR. Actions fijadas por SHA. CODEOWNERS y 1 aprobación en `missions/` y `.github/` | `zizmor` o `actionlint` en la CI (herramienta exacta a verificar en la fase 1) |
| T11 | F6 | T | Una dependencia o imagen comprometida | `go.sum`, `package-lock.json`, imágenes por digest, `toolchain` fijada. Dependabot. `govulncheck`, `npm audit`, escaneo de imágenes y de secretos, SBOM | Jobs de seguridad que bloquean con severidad alta o crítica |
| T12 | F6 | S, T | Binario de release falsificado | Checksums SHA-256, firma sin claves (Sigstore/cosign vía OIDC de GitHub) y atestación de procedencia de GitHub. El README explica cómo verificar | Job de release que verifica su propia firma antes de publicar |
| T13 | F1 | I | El puerto del Codespace queda público por error | La visibilidad privada es la predeterminada. Aun así la API exige el token. `forja codespace` advierte si detecta el puerto público. El CLI nunca lee, imprime ni registra `GITHUB_TOKEN` | Revisión de código y prueba de que el logger redacta variables `*TOKEN*` |
| T14 | F7 | T | Un archivo de progreso importado está manipulado | Esquema estricto, tamaño ≤ 1 MiB, sin HTML; los valores se recalculan al importar. No da privilegios: solo desbloquea contenido | Fuzz del importador |
| T16 | F5 | E, T | Las sondas o la siembra del taller ejecutan código de la misión o del jugador fuera del taller | Las sondas son listas fijas de órdenes de solo lectura con **argv constante** (`internal/taller`); los parámetros de la misión (rutas, nombres) van como argumentos separados y validados, nunca interpolados en un script. La siembra (archivos, repositorios Git, servicios) usa tar con `docker cp` y órdenes git fijas. Todo se ejecuta **dentro** del contenedor `forja-taller` (`docker exec`), nunca en el anfitrión. La sonda `taller.entorno` lee el `~/.profile` del jugador, pero dentro del taller, con tiempo y salida acotados | `TestRechazaContenidoMalicioso` (rutas y nombres inválidos), `go test ./internal/taller`, CI real |
| T17 | F5 | E | Las capacidades extra del taller permiten salir del contenedor | Solo existe `NET_ADMIN` (lista cerrada en `internal/mission`), solo en misiones sin modo emulado; afecta al espacio de nombres de red del propio taller. Nada de `--privileged`, `SYS_ADMIN` ni montajes del anfitrión | Validación del cargador; revisión de `internal/real/taller.go` |
| T15 | Todas | I | Telemetría o fuga de datos | No hay telemetría, cuentas ni peticiones a terceros. Fuentes tipográficas propias del sitio. La CSP bloquea `connect-src` externos | Prueba E2E que falla si hay peticiones de red a orígenes no permitidos |

## 4. Fuera de alcance (riesgos aceptados y documentados)

- **Paquetes de la imagen del taller**: la base `debian:trixie-slim` está fijada por digest, pero los paquetes (`git`, `curl`, `jq`...) se instalan desde los espejos de Debian al construirla y siguen sus actualizaciones de seguridad; no se fijan versiones exactas (los espejos retiran las antiguas). La imagen se construye en la máquina del jugador, no se publica.

- **Host ya comprometido**, o un jugador que ejecuta comandos destructivos por su cuenta en su terminal. El juego enseña y advierte, pero no puede impedirlo.
- **Clickjacking en GitHub Pages:** Pages no permite enviar el header `frame-ancestors`, y esa directiva no funciona en `<meta>`. Se mitiga porque el sitio no tiene acciones sensibles: todo es local al navegador.
- **Las misiones de CKS con privilegios** (AppArmor, Falco, seccomp) son intrínsecamente más riesgosas. Llevan una advertencia y se recomienda hacerlas en Codespaces.
- **Mantenedor malicioso:** se mitiga con revisión obligatoria y protección de rama, pero no se elimina.

## 5. Estado de verificación (fases 1 y 2a)

Implementadas y en CI: T1, T2, T3 (cargador estricto + `TestRechazaContenidoMalicioso` + `TestSolucionesNoEmbebidas`), T5, T6, T7, T8 (límites + estrés de 10 000 comandos), T10 (`actionlint`, `zizmor`, permisos mínimos, acciones fijadas por SHA), T11 (govulncheck, npm audit, gitleaks, licencias, SBOM), T14 (`FuzzImportar`, `TestImportarNoConfiaEnXP`) y T15 (E2E sin peticiones a otros orígenes).

Fase 2a: T9 para el taller (`--memory 512m`, `--cpus 1`, `--pids-limit 256`; servicios con `--memory 64m`), T6 ampliado al taller, a sus servicios, a la red `forja-red` y a la imagen local (todo con la etiqueta de Forja; `clean` y `reset` no tocan nada sin ella), T16 y T17.

**Fase 2b (D22):** las misiones ya no van dentro del WASM. La web las pasa al motor con `cargar`, y el motor las vuelve a validar con el cargador estricto (T3). También rechaza rutas fuera del paquete, paquetes de más de 4 MiB o 2000 archivos y un índice que no coincida con las misiones (`TestCargarRechaza`). El índice solo sirve para recalcular la XP del progreso importado (T14), acotada por `ParseIndice`. Los paquetes publicados nunca llevan `solucion/*.sh` (`TestPaquetesSinSoluciones`).

Pendientes: T4 (política de manifiestos: llega en la fase 4), T12 (releases firmadas: fase 12) y T13 (aviso de puerto público en Codespaces: la prueba manual del 2026-12-28 salió bien, pero `forja codespace` aún no detecta el puerto público).

## 6. Verificación continua
- Fuzzing con Go native fuzzing (`testing.F`) sobre `shellparse`, el cargador de misiones, el motor de rutas de `check`, el importador de progreso y el parser de HCL del emulador. La CI corre un tiempo corto por cada objetivo; un job nocturno corre más.
- `go test -race` en todo el árbol.
- Estrés con umbral de memoria (web y servidor).
- Este documento se revisa en cada fase. Cualquier ruta nueva de la API o sonda nueva exige actualizar esta tabla.
