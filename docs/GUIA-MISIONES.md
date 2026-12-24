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

Cada afirmación tiene una `ruta` y **un** operador:

| Operador | Ejemplo |
|---|---|
| `existe` | `{ ruta: State, existe: true }` |
| `igual` / `distinto` | `{ ruta: spec.replicas, igual: 3 }` (los tipos importan: `"8080"` ≠ `8080`) |
| `coincide` | expresión regular RE2 (máx. 256 caracteres) |
| `mayor_igual` / `menor_igual` | números |
| `contiene` | subcadena o elemento de una lista |
| `cuenta` | número de valores de una ruta con `[*]` |

Rutas: `a.b`, `a["clave/rara"]`, `a[0]`, `a[*].b`. Con `[*]`, todas las coincidencias deben cumplir el operador. Añade `mensaje` para explicar al jugador qué falló.

## `es.md`

Cinco secciones `##` obligatorias: **Caso real**, **Concepto**, **Reto**, **Solución explicada** (el porqué de cada parte) y **Errores comunes**. Markdown seguro: encabezados `###`, listas, código, negrita, cursiva y enlaces `https`. El HTML se muestra como texto.

## Soluciones de prueba

- Comandos simples, uno por línea, sin tuberías ni variables: el emulador reproduce las mismas líneas.
- `correcta.sh` debe dejar el estado listo para validar (p. ej. `kubectl rollout status`).
- `incorrecta.sh` debe reproducir un **error común real** (puerto invertido, réplicas de menos...), no algo absurdo.

## Comprobaciones antes del PR

```bash
go test ./internal/mission/ ./internal/emu/ ./internal/golden/
make matriz
```

La CI real captura la salida de las herramientas (golden) y compara el emulador con ella. Si tu misión introduce una sonda o un tipo nuevo de objeto, añade su normalización en `internal/golden` y documenta en `docs/EMULADOR.md` qué se compara.
