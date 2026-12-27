## Caso real

Un manifiesto de Kubernetes suele llevar varios objetos en un archivo, scripts incrustados y bloques repetidos para cada entorno. Repetirlos a mano es la receta perfecta para que pruebas y producción acaben distintos sin que nadie lo note.

## Concepto

**Varios documentos** en un archivo se separan con `---` en su propia línea (es lo que usa `kubectl apply -f` con varios objetos).

**Bloques de texto** para valores de varias líneas:

```
literal: |      # conserva los saltos de línea
  linea 1
  linea 2
plegado: >      # une las líneas con espacios (útil para párrafos)
  esto queda
  en una línea
```

**Anclas y alias** evitan repetir:

```
base: &base          # &nombre define un ancla
  replicas: 2
pruebas: *base       # *nombre reutiliza el valor entero
produccion:
  <<: *base          # clave de fusión: hereda y después sobrescribe
  replicas: 5
```

La clave de fusión `<<` la admiten las herramientas habituales (Docker Compose, Ansible, el analizador de Forja), aunque no es parte del núcleo de YAML 1.2. Kubernetes procesa los YAML con un analizador que también la entiende, pero muchos equipos prefieren evitarla en manifiestos.

## Reto

Crea `~/despliegue.yaml` con **dos documentos**:

1. El primero, con `tipo: config` y una clave `script` cuyo valor sea exactamente estas tres líneas (bloque literal):

   ```
   #!/bin/sh
   echo hola
   echo adios
   ```

2. El segundo, con `tipo: entornos`; un ancla `base` con `replicas: 2` e `imagen: nginx:1.30-alpine`; `pruebas` igual que `base` (alias), y `produccion` que herede de `base` con `replicas: 5`.

## Solución explicada

```
cat > ~/despliegue.yaml <<'EOF'
tipo: config
script: |
  #!/bin/sh
  echo hola
  echo adios
---
tipo: entornos
base: &base
  replicas: 2
  imagen: nginx:1.30-alpine
pruebas: *base
produccion:
  <<: *base
  replicas: 5
EOF
```

El `|` guarda un salto de línea al final del bloque; `|-` lo quitaría.

## Errores comunes

- **`>` en lugar de `|`**: las tres líneas se juntan en una.
- **Sangría irregular dentro del bloque**: el bloque termina en la primera línea menos sangrada.
- **Usar el alias antes de definir el ancla**: el ancla debe aparecer primero en el documento.
- **Anclas entre documentos**: un ancla solo vale dentro de su propio documento.
