## Caso real

Casi toda la infraestructura moderna se configura en YAML: Docker Compose, Kubernetes, GitHub Actions, Ansible. Un espacio de más o un tabulador rompe un despliegue entero. Hoy te toca arreglar el archivo que dejó un compañero.

## Concepto

YAML representa datos con tres piezas:

```
# mapa: clave, dos puntos, espacio y valor
nombre: tienda
# lista: guion y espacio, todos en la misma columna
puertos:
  - 80
  - 443
# anidar = sangrar con espacios (nunca tabuladores)
base_de_datos:
  host: db.forja.test
```

Los **escalares** tienen tipo:

| Escribes | Es |
|---|---|
| `2`, `3.5` | número |
| `true`, `false` | booleano |
| `null` o `~` | nulo |
| `hola`, `"2"`, `'true'` | cadena |

Con comillas siempre es una cadena. YAML 1.2 (el que usan Kubernetes y la mayoría de herramientas modernas) ya no trata `yes`, `no`, `on` o `si` como booleanos: son texto.

Errores típicos: mezclar sangrías, usar tabuladores, olvidar el espacio tras `:` o `-`.

En modo emulado y real, `forja check` analiza el archivo con un analizador YAML y, si no es válido, te dice en qué línea falla.

## Reto

Arregla `~/app/config.yaml` para que sea un YAML válido con estos datos:

- `nombre`: la cadena `tienda`
- `version`: el **número** 2
- `activo`: el **booleano** verdadero
- `puertos`: una lista con 80 y 443
- `base_de_datos`: un mapa con `host: db.forja.test` y `usuario: admin`

## Solución explicada

```
cat > ~/app/config.yaml <<'EOF'
nombre: tienda
version: 2
activo: true
puertos:
  - 80
  - 443
base_de_datos:
  host: db.forja.test
  usuario: admin
EOF
```

También puedes editarlo con `nano`. Activa en tu editor la opción de mostrar espacios y tabuladores: es la forma más rápida de ver dónde está el problema.

## Errores comunes

- **Tabuladores**: «found character that cannot start any token». Sustitúyelos por espacios.
- **Sangría distinta en la misma lista**: los `-` deben ir en la misma columna.
- **`version: "2"`**: es una cadena. Muchas herramientas fallan si esperan un número.
- **`activo: si`** o **`yes`**: en YAML 1.2 es texto, no un booleano.
- **Falta el espacio después de `:`** (`host:db`): se lee como una sola cadena.
