# Contribuir a Forja

¡Gracias! Forja es un proyecto comunitario en español primero.

## Reglas básicas

1. **Firma tus commits (DCO).** Cada commit debe llevar `Signed-off-by: Nombre <correo>` (`git commit -s`). Al hacerlo certificas el [Developer Certificate of Origin](https://developercertificate.org/): tienes derecho a aportar ese trabajo bajo la licencia del proyecto (Apache-2.0).
2. **Las misiones son contenido no confiable.** Entran solo por pull request, con revisión de CODEOWNERS. El juego nunca carga misiones remotas mientras corre.
3. **No inventes comandos, flags ni APIs.** Cita la documentación oficial en la matriz (`curriculum/matriz.yaml`) y en el texto de la misión.
4. **Valida el estado, no el texto.** Una misión comprueba lo que quedó en Docker o en el clúster, nunca la línea que escribió el jugador.
5. **Toda misión trae dos soluciones probadas:** `solucion/correcta.sh` (debe pasar) y `solucion/incorrecta.sh` (debe fallar), en cada modo declarado. La CI lo comprueba.

## Flujo de trabajo

```bash
make vet test test-race     # Go
make web e2e                # interfaz web y Playwright
make matriz                 # si cambiaste la matriz o añadiste una misión
```

La CI ejecuta además las pruebas reales (`real.yml`: Docker + kind en Ubuntu y el devcontainer de Codespaces), los escaneos de seguridad (`security.yml`), las licencias, el SBOM y los presupuestos de tamaño, carga y memoria. El build falla si se exceden.

## Crear una misión

Lee la [guía para crear misiones](docs/GUIA-MISIONES.md). Resumen:

- `missions/<ruta>/<id>/mision.yaml`: datos declarativos validados por `missions/schema/mission.schema.json` y por `internal/mission`.
- `missions/<ruta>/<id>/es.md`: caso real, concepto, reto, solución explicada y errores comunes.
- `missions/<ruta>/<id>/solucion/{correcta,incorrecta}.sh`: comandos simples, uno por línea (también se reproducen en el emulador).
- Imágenes de contenedor: solo las de `missions/policy/imagenes.yaml`, fijadas por digest.
- Actualiza `curriculum/matriz.yaml` para que el concepto apunte a tu misión y ejecuta `make matriz`.

## Seguridad

No abras issues públicos para vulnerabilidades: sigue [SECURITY.md](SECURITY.md).
