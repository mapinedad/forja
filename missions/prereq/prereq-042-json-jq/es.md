## Caso real

Las API, `kubectl get -o json`, `docker inspect` o la consola de cualquier nube devuelven JSON. Saber sacar justo el dato que necesitas, sin abrir el archivo ni copiar a mano, ahorra horas.

## Concepto

**JSON** tiene objetos `{"clave": valor}`, arrays `[1, 2]`, cadenas entre comillas dobles, números, `true`/`false` y `null`. Es más estricto que YAML: comillas dobles obligatorias, sin comentarios y sin coma final.

**jq** procesa JSON con filtros que se encadenan con `|`:

| Filtro | Resultado |
|---|---|
| `.` | el documento entero, formateado |
| `.servicios` | el valor de una clave |
| `.servicios[0]` | el primer elemento |
| `.servicios[]` | cada elemento, uno detrás de otro |
| `.servicios[] \| .nombre` | el nombre de cada servicio |
| `select(.activo)` | deja pasar solo los que cumplen |
| `[ ... ]` | junta los resultados en un array |
| `length`, `keys`, `map(.x)`, `sort_by(.x)` | funciones útiles |

Opciones: `-r` (cadenas sin comillas, para usar en scripts) y `-c` (salida compacta en una línea).

## Reto

A partir de `~/datos/servicios.json`:

1. Guarda en `~/activos.txt` los **nombres** de los servicios activos, uno por línea y sin comillas.
2. Guarda en `~/backend.json` un **array JSON** con los puertos de los servicios del equipo `backend`.

## Solución explicada

```
cd ~
jq . datos/servicios.json
jq -r '.servicios[] | select(.activo) | .nombre' datos/servicios.json > activos.txt
jq '[.servicios[] | select(.equipo == "backend") | .puerto]' datos/servicios.json > backend.json
cat backend.json
```

Las comillas simples alrededor del filtro impiden que el shell interprete `|`, `[` o `"`.

## Errores comunes

- **Olvidar `-r`**: las líneas quedan como `"web"`, con comillas.
- **Comillas dobles alrededor del filtro**: el shell se come las comillas internas de `"backend"`.
- **Olvidar los corchetes**: sin `[ ]`, jq imprime dos números sueltos, que no son un único JSON válido.
- **`select(.activo == "true")`**: `true` es un booleano, no la cadena `"true"`.
