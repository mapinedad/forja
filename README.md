# Forja

**Aprende contenedores, orquestación, infraestructura como código y automatización practicando en laboratorios.** Desde cero, aunque nunca hayas abierto una terminal, hasta nivel de certificación (CKA, CKAD, CKS, Terraform Associate).

Gratuito, open source (Apache-2.0), sin cuentas ni telemetría.

> Estado: **fase 2a**. Hay 31 misiones: las 29 de la ruta de Prerrequisitos (terminal, Linux, redes, Git, YAML y JSON), un contenedor web con Docker y un Deployment con Kubernetes. El plan completo está en [`docs/PLAN.md`](docs/PLAN.md) y el estado actual en [`docs/ESTADO.md`](docs/ESTADO.md).

## Tres formas de jugar, mismas misiones

| Modo | Qué necesitas | Qué pasa |
|---|---|---|
| **Emulado** (web) | Un navegador | Todo corre en tu navegador (WebAssembly). Nada se ejecuta de verdad. Ideal para empezar. Qué se emula y qué no: [`docs/EMULADOR.md`](docs/EMULADOR.md) |
| **Codespaces** | Una cuenta de GitHub | Herramientas reales en la nube, con **tu** cuota gratuita. Lee antes [`docs/CODESPACES.md`](docs/CODESPACES.md): consumo y cómo detenerlo. |
| **Local** | Linux, macOS o Windows con WSL2; Docker; para Kubernetes, kind y kubectl | Herramientas reales en tu máquina. El juego prepara el escenario y valida el estado. |

En todos los modos el juego valida el **estado resultante** (por ejemplo, que el contenedor esté en ejecución con el puerto publicado), nunca el texto exacto del comando.

## Empezar en modo local

```bash
git clone https://github.com/mapinedad/forja && cd forja
make build                       # requiere Go (versión en go.mod)
./bin/forja doctor               # revisa requisitos; no modifica nada
./bin/forja start docker-001-primer-contenedor
./bin/forja show                 # lee el reto
# ...resuelve el reto en tu terminal...
./bin/forja check                # valida
./bin/forja ui                   # opcional: la misma interfaz web, conectada a tu máquina
```

Para las misiones de Prerrequisitos, `forja start` prepara el **taller**: un contenedor Linux propio de Forja (`forja-taller`, Debian 13) que se construye en tu máquina la primera vez. Entra con `forja shell`; nada de lo que hagas ahí toca tu sistema.

Para las misiones de Kubernetes, `forja start` crea un clúster **kind** dedicado llamado `forja` (Kubernetes v1.37.0, imagen fijada por digest) con un kubeconfig propio en `~/.local/state/forja/kubeconfig`. Ejecuta `eval "$(forja env)"` en tu terminal para que `kubectl` apunte a él.

**Garantías:** Forja nunca modifica `~/.kube/config`, nunca toca contextos ni clústeres tuyos y solo borra lo que puede demostrar que creó: etiqueta propia, o nombre de la misión creado después de `forja start`. `forja clean --all` lo deja todo como estaba.

## Desarrollo

```bash
make test        # pruebas Go (unitarias, integración, golden emulador vs real)
make test-race   # detector de carreras
make fuzz        # fuzzing de los parsers (FUZZTIME=30s por defecto)
make web         # motor WASM + interfaz web (web/dist)
make e2e         # Playwright
make test-real   # solo en CI o devcontainer: crea y borra contenedores y un clúster kind
make matriz      # regenera docs/MATRIZ-COBERTURA.md
```

## Documentación

- [Arquitectura](docs/ARQUITECTURA.md) · [Modelo de amenazas](docs/MODELO-AMENAZAS.md) · [Matriz de cobertura](docs/MATRIZ-COBERTURA.md)
- [Plan por fases](docs/PLAN.md) · [Estado](docs/ESTADO.md)
- [Guía para crear misiones](docs/GUIA-MISIONES.md) · [Qué emula el emulador](docs/EMULADOR.md)
- [Contribuir](CONTRIBUTING.md) · [Seguridad](SECURITY.md) · [Código de conducta](CODE_OF_CONDUCT.md)

## Licencia

[Apache-2.0](LICENSE). Copyright 2026 Marcos Pineda y colaboradores de Forja. Ver [NOTICE](NOTICE).
