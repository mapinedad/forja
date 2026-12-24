# Estado del proyecto

**Fase actual:** 0, diseño. **Entregada; pendiente de aprobación.**
**Última actualización:** 2026-12-24

## Decisiones tomadas
| ID | Decisión | Fecha |
|---|---|---|
| D1 | Apache-2.0, gratuito, open source | 2026-12-23 |
| D2 | Costo de servidores cero (GitHub Pages; el cómputo real lo aporta el jugador) | 2026-12-23 |
| D3 | Emulador para los niveles 0–2 completos y una selección de 3–4; el resto, solo modo real | 2026-12-23 |
| D4 | Real local: 8 GB / 4 núcleos; web: 4 GB / 2 Mbps | 2026-12-23 |
| D5 | OpenTofu incluido, Terraform opcional; HCP Terraform solo como teoría | 2026-12-23 |
| D6 | Misiones de terceros solo por PR; sin carga remota mientras el juego corre | 2026-12-23 |
| D7 | Pruebas reales en GitHub Actions sobre un repositorio del usuario | 2026-12-23 |
| D8 | **kind por defecto** (fidelidad kubeadm para CKA y CKS); k3d como modo ligero opcional. *Cambia la recomendación inicial de k3d* | 2026-12-23 (propuesta) |
| D9 | Sondas como lista cerrada de comandos de solo lectura con argv fijo; el emulador produce el mismo JSON | 2026-12-23 (propuesta) |
| D10 | Clúster fijado en Kubernetes 1.37.0, la versión de los exámenes | 2026-12-23 (propuesta) |
| D11 | Nombre definitivo: **Forja** | 2026-12-24 |

## Hecho
- Verificación de temarios: CKA, CKAD y CKS (v1.37) y Terraform Associate 004 (Terraform 1.12).
- Verificación de versiones: kind, k3d, Helm, OpenTofu, Terraform, ansible-core, Flux, Argo CD, Compose, Gateway API y xterm.js.
- Verificación de cuotas y puertos de Codespaces.
- Prototipo Go→WASM medido: 1.61 MB gzip, 1.18 MB brotli, 62 ms de arranque en Node 22.
- Documentos: `ARQUITECTURA.md`, `MODELO-AMENAZAS.md`, `MATRIZ-COBERTURA.md` (generado), `PLAN.md`.
- `curriculum/matriz.yaml` y `examenes.yaml` como fuente única, más `tools/matriz.py` (validación y generación). Resultado: 194 conceptos, 0 competencias sin mapear, 9 conceptos sin laboratorio viable.

## Pendiente (bloqueante para la fase 1)
- Aprobación de la fase 0.
- `owner/repo` de GitHub.
- Confirmar Apache-2.0 para el contenido y el titular del copyright en NOTICE.

## Pendiente (no bloqueante)
- Verificar en la fase 1: los nombres de las variables de entorno de Codespaces para la validación de Origin, la versión exacta de la feature `docker-in-docker`, las herramientas de seguridad de la CI y la compresión que aplica GitHub Pages.
- Comprobación automática de los enlaces de la matriz (lychee u otra herramienta) en la CI.
- 9 conceptos sin laboratorio viable: ver `MATRIZ-COBERTURA.md`.

## Resuelto el 2026-12-24
- `proxy.golang.org` y `sum.golang.org` accesibles (HTTP 200 verificado).

## Limitaciones conocidas
- En este entorno no hay daemon de Docker: las pruebas reales solo corren en Actions.
- macOS y Windows/WSL2 no tienen pruebas reales automatizadas (limitación de los runners alojados).
- Nada está construido todavía: la cobertura real es 0.
