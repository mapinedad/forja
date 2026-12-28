# Guía para crear misiones (v0)

Una misión enseña uno o más conceptos de la matriz (`curriculum/matriz.yaml`) con un reto práctico cuyo **estado resultante** se valida en los modos que declare.

## Estructura

```
missions/<ruta>/<id>/
├── mision.yaml          # datos declarativos (esquema: missions/schema/mission.schema.json)
├── es.md                # contenido en español
└── solucion/
    ├── correcta.sh      # debe PASAR la validación (solo la ejecuta la CI)
    └── incorrecta.sh    # debe FALLAR la validación (un error común)
```

`<ruta>` es una de: `prereq`, `docker`, `kubernetes`, `helm`, `iac`, `ansible`, `cicd`, `obs`, `seguridad`, `proyectos`. El directorio debe coincidir con `ruta` e `id`.

## Módulo del motor emulado

En el navegador cada misión se juega con el WASM de su módulo (D22), que se deduce solo de lo que la misión valida y prepara:
- Sondas `taller.*` o `requisitos.taller: true`: módulo **prereq** (shell, Git, jq y red).
- Sondas `docker.contenedor` o `kube.objeto`, `escenario.namespace` o `escenario.limpiar.contenedores`: módulo **contenedores**.

Una misión que mezcle los dos se rechaza al cargarla, porque todavía no hay un módulo con ambos.

## `mision.yaml`

Ejemplo real: [`missions/docker/docker-001-primer-contenedor/mision.yaml`](../missions/docker/docker-001-primer-contenedor/mision.yaml).

| Campo | Reglas |
|---|---|
| `apiVersion`, `kind` | `forja/v1alpha1`, `Mision` |
| `id` | kebab-case, ≤ 64 caracteres, único |
| `nivel` | 0–4 |
| `conceptos` | IDs de la matriz (p. ej. `K-006`); la matriz debe apuntar a esta misión |
| `modos` | `emulado`, `codespaces`, `local` (cada modo declarado se prueba en la CI) |
| `requisitos` | `cpu`, `ram_mb`, `disco_mb`, `herramientas` (`docker`, `kind`, `kubectl`), `cluster` |
| `imagenes` | `ref` (repo:etiqueta) + `digest` sha256; deben estar en `missions/policy/imagenes.yaml` |
| `escenario` | `namespace` (`forja-*`, exige `cluster: true`) y `psa` (`baseline`/`restricted`); `limpiar.contenedores` (`forja-*`) |
| `validacion` | lista de sondas con afirmaciones (ver abajo) |
| `pistas` | exactamente 3, de más general a casi la solución |
| `pruebas` | rutas a `solucion/*.sh` |

Prohibido, por seguridad (el cargador lo rechaza): campos desconocidos, etiquetas YAML (`!!python...`), anclas y alias, varios documentos, sondas que no estén en la lista cerrada, contenedores o namespaces fuera de `forja-*`, imágenes sin digest.

### Sondas y afirmaciones

Sondas disponibles (solo lectura, argv fijo):

- `docker.contenedor` + `nombre`: el documento de `docker container inspect`.
- `kube.objeto` + `tipo` (`deployment`, `replicaset`, `pod`, `service`, `namespace`) + `nombre` + `namespace`: el documento de `kubectl get -o json` en el clúster `forja`.

Sondas del **taller** (exigen `requisitos.taller: true`; definidas en `internal/taller`):

| Sonda | Parámetros | Documento |
|---|---|---|
| `taller.archivo` | `ruta`, `formato` opcional (`yaml`, `json`) | `tipo`, `modo` (`640`), `propietario`, `grupo`, `tamano`, `contenido`, `lineas`; en directorios `entradas` y `num_entradas`; con formato, `datos` o `error_formato` |
| `taller.usuario` / `taller.grupo` | `nombre` | `uid`, `gid`, `home`, `shell`, `grupos` / `gid`, `miembros` |
| `taller.procesos` | — | `por_comando["sleep 900"]` → `usuario`, `estado`, `cuenta` |
| `taller.entorno` | `nombre` opcional (orden a resolver) | entorno de una terminal de login nueva: `variables`, `path`, `comando` |
| `taller.git` | `ruta` | `rama`, `ramas`, `remotas`, `commits` (`arbol`, `padres`, `mensaje`), `mensajes`, `seguidos`, `estado` (`limpio`, `preparados`, `modificados`, `sin_seguimiento`, `ignorados`, `conflictos`), `remotos`, `operacion` |
| `taller.puertos` | — | `tcp["8000"].alcance` (`todas`, `local` o la IP), `udp[...]` |
| `taller.resolucion` | `nombre` | `direcciones` |
| `taller.certificado`* | `ruta` (`.crt`; la clave, misma ruta `.key`) | `cn`, `san`, `dias`, `autofirmado`, `clave_coincide` |
| `taller.red`* | — | `interfaces` (`tipo`, `activa`, `direcciones`), `rutas` |
| `taller.cortafuegos`* | — | `tablas["inet filtro"].CADENA` → `gancho`, `politica`, `reglas` |

\* Solo modo real: no se permiten en misiones con modo emulado.

Escenario del taller (todo son **datos**: Forja ejecuta órdenes fijas, nunca texto de la misión como código):

- `escenario.archivos`: archivos y directorios iniciales (`ruta`, `contenido`, `modo`, `propietario` `forja`/`root`, `dir`).
- `escenario.repositorios`: repositorios Git con su historia (`commits` con `mensaje`, `rama`, `desde`, `archivos`, `borrar`, `solo_remoto`; `remoto` crea un repositorio desnudo enlazado como `origin`). Autor y fechas fijos: los hashes son reproducibles.
- `escenario.servicios`: servicios del catálogo (`web`). La misión debe declarar su imagen en `imagenes`.
- `requisitos.capacidades: [NET_ADMIN]`: el taller puede cambiar su propia red (solo misiones sin modo emulado).

Cada afirmación tiene una `ruta` y **un** operador:

| Operador | Ejemplo |
|---|---|
| `existe` | `{ ruta: State, existe: true }` |
| `igual` / `distinto` | `{ ruta: spec.replicas, igual: 3 }` (los tipos importan: `"8080"` ≠ `8080`) |
| `coincide` | expresión regular RE2 (máx. 256 caracteres) |
| `mayor_igual` / `menor_igual` | números |
| `contiene` | subcadena, elemento de una lista o clave de un mapa |
| `no_contiene` | lo contrario (se cumple si el valor no existe) |
| `cuenta` | número de valores de una ruta con `[*]` |

Rutas: `a.b`, `a["clave/rara"]`, `a[0]`, `a[*].b`. Con `[*]`, todas las coincidencias deben cumplir el operador. Añade `mensaje` para explicar al jugador qué falló.

## `es.md`

Cinco secciones `##` obligatorias: **Caso real**, **Concepto**, **Reto**, **Solución explicada** (el porqué de cada parte) y **Errores comunes**. Markdown seguro: encabezados `###`, listas, código, negrita, cursiva y enlaces `https`. El HTML se muestra como texto.

## Soluciones de prueba

- Son scripts de bash (`set -euo pipefail`). En misiones del taller se ejecutan **dentro del taller como el jugador**: `forja shell < solucion.sh` en modo real y la terminal emulada en modo emulado. Deben terminar con código 0 también en la incorrecta (usa `|| true` si una orden falla a propósito).
- `correcta.sh` debe dejar el estado listo para validar (p. ej. `kubectl rollout status`).
- `incorrecta.sh` debe reproducir un **error común real** (puerto invertido, réplicas de menos...), no algo absurdo.

## Comprobaciones antes del PR

```bash
go test ./internal/mission/ ./internal/emu/ ./internal/golden/
make matriz
```

La CI real captura la salida de las herramientas (golden) y compara el emulador con ella. Si tu misión introduce una sonda o un tipo nuevo de objeto, añade su normalización en `internal/golden` y documenta en `docs/EMULADOR.md` qué se compara.
