# Matriz de cobertura

> **Archivo generado** por `make matriz` (cmd/forja-matriz) a partir de `curriculum/matriz.yaml`, `curriculum/examenes.yaml` y `missions/`. No lo edites a mano.

> Fecha de los temarios: 2026-12-23. Exámenes CKA, CKAD y CKS sobre Kubernetes v1.37; Terraform Associate 004 (Terraform 1.12).

> **Regla:** un concepto está **construido** solo si su misión existe en `missions/` y la CI prueba que la solución correcta pasa y la incorrecta falla en cada modo declarado. Todo lo demás está **pendiente**.

> Las fuentes son la documentación oficial. Los enlaces se comprueban con el job semanal de enlaces de la CI (`enlaces.yml`).


## Resumen

| Métrica | Valor |
|---|---|
| Conceptos | 194 |
| Misiones planificadas (IDs únicos) | 184 |
| Conceptos con laboratorio planificado | 185 |
| Conceptos **sin laboratorio viable** hoy | 9 |
| Conceptos con modo Emulado / Codespaces / Local | 106 / 182 / 181 |
| Conceptos **construidos** (misión en `missions/` probada en CI) | **3** |


## Cobertura de los temarios oficiales

| Examen | Competencias | Construidas | Con laboratorio planificado | Sin laboratorio viable | Sin mapear |
|---|---|---|---|---|---|
| CKA (Kubernetes v1.37) | 27 | 1 | 24 | 2 | 0 |
| CKAD (Kubernetes v1.37) | 23 | 1 | 22 | 0 | 0 |
| CKS (Kubernetes v1.37) | 26 | 0 | 24 | 2 | 0 |
| TA (Terraform Associate 004 (Terraform 1.12)) | 37 | 0 | 33 | 4 | 0 |


### CKA

| Competencia | Descripción (parafraseada) | Conceptos | Estado |
|---|---|---|---|
| CKA-CA-1 | Gestionar RBAC | K-024 | Pendiente: laboratorio planificado (F4) |
| CKA-CA-2 | Preparar la infraestructura para instalar un clúster | K-041 | Pendiente: sin laboratorio viable |
| CKA-CA-3 | Crear y gestionar clústeres con kubeadm | K-041 | Pendiente: sin laboratorio viable |
| CKA-CA-4 | Gestionar el ciclo de vida del clúster | K-039, K-042 | Pendiente: laboratorio planificado (F10) |
| CKA-CA-5 | Implementar un plano de control en alta disponibilidad | K-043 | Pendiente: laboratorio planificado (F10) |
| CKA-CA-6 | Instalar componentes del clúster con Helm y Kustomize | K-028, K-040, H-001 | Pendiente: laboratorio planificado (F4,5,10) |
| CKA-CA-7 | Entender las interfaces de extensión (CNI, CSI, CRI) | K-036 | Pendiente: laboratorio planificado (F10) |
| CKA-CA-8 | Entender CRDs e instalar y configurar operadores | K-034 | Pendiente: laboratorio planificado (F10) |
| CKA-WS-1 | Despliegues, actualizaciones progresivas y rollback | K-007 | Pendiente: laboratorio planificado (F4) |
| CKA-WS-2 | ConfigMaps y Secrets para configurar aplicaciones | K-009, K-010 | Pendiente: laboratorio planificado (F4) |
| CKA-WS-3 | Autoescalado de cargas de trabajo | K-027 | Pendiente: laboratorio planificado (F4) |
| CKA-WS-4 | Primitivas para despliegues robustos y autorreparables | K-006, K-012 | Construido (al menos un concepto) |
| CKA-WS-5 | Admisión y planificación de Pods (límites, afinidad de nodo, etc.) | K-013, K-026 | Pendiente: laboratorio planificado (F4) |
| CKA-SN-1 | Conectividad entre Pods | K-022 | Pendiente: laboratorio planificado (F4) |
| CKA-SN-2 | Definir y aplicar NetworkPolicies | K-021 | Pendiente: laboratorio planificado (F4) |
| CKA-SN-3 | Servicios ClusterIP, NodePort, LoadBalancer y endpoints | K-008 | Pendiente: laboratorio planificado (F4) |
| CKA-SN-4 | Gateway API para tráfico de entrada | K-020 | Pendiente: laboratorio planificado (F4) |
| CKA-SN-5 | Controladores y recursos Ingress | K-019 | Pendiente: laboratorio planificado (F4) |
| CKA-SN-6 | Entender y usar CoreDNS | K-022 | Pendiente: laboratorio planificado (F4) |
| CKA-ST-1 | StorageClasses y aprovisionamiento dinámico | K-018 | Pendiente: laboratorio planificado (F4) |
| CKA-ST-2 | Tipos de volumen, modos de acceso y políticas de reclamación | K-018 | Pendiente: laboratorio planificado (F4) |
| CKA-ST-3 | Gestionar PV y PVC | K-018 | Pendiente: laboratorio planificado (F4) |
| CKA-TS-1 | Diagnosticar clústeres y nodos | P-011, K-038, X-005 | Pendiente: laboratorio planificado (F2,10) |
| CKA-TS-2 | Diagnosticar componentes del clúster | K-037, X-005 | Pendiente: laboratorio planificado (F10) |
| CKA-TS-3 | Monitorizar uso de recursos del clúster y aplicaciones | K-032, O-009 | Pendiente: laboratorio planificado (F4,9) |
| CKA-TS-4 | Gestionar y evaluar flujos de salida de contenedores (logs) | K-011 | Pendiente: laboratorio planificado (F4) |
| CKA-TS-5 | Diagnosticar servicios y redes | K-022, K-030, X-003 | Pendiente: laboratorio planificado (F4) |

### CKAD

| Competencia | Descripción (parafraseada) | Conceptos | Estado |
|---|---|---|---|
| CKAD-ADB-1 | Definir, construir y modificar imágenes de contenedor | D-009, D-010, D-011 | Pendiente: laboratorio planificado (F3) |
| CKAD-ADB-2 | Elegir el recurso de carga adecuado (Deployment, DaemonSet, CronJob...) | K-003, K-006, K-014, K-015 | Construido (al menos un concepto) |
| CKAD-ADB-3 | Patrones de Pod multicontenedor (sidecar, init y otros) | K-016 | Pendiente: laboratorio planificado (F4) |
| CKAD-ADB-4 | Volúmenes persistentes y efímeros | K-017, K-018 | Pendiente: laboratorio planificado (F4) |
| CKAD-ADP-1 | Estrategias de despliegue (blue/green, canary) con primitivas de Kubernetes | K-029 | Pendiente: laboratorio planificado (F4) |
| CKAD-ADP-2 | Deployments y actualizaciones progresivas | K-007 | Pendiente: laboratorio planificado (F4) |
| CKAD-ADP-3 | Desplegar paquetes existentes con Helm | H-001, H-002 | Pendiente: laboratorio planificado (F5) |
| CKAD-ADP-4 | Kustomize | K-028 | Pendiente: laboratorio planificado (F4) |
| CKAD-AOM-1 | Deprecaciones de API | K-031 | Pendiente: laboratorio planificado (F4) |
| CKAD-AOM-2 | Sondas y chequeos de salud | K-012 | Pendiente: laboratorio planificado (F4) |
| CKAD-AOM-3 | Herramientas CLI para monitorizar aplicaciones | K-002, K-032 | Pendiente: laboratorio planificado (F4) |
| CKAD-AOM-4 | Logs de contenedores | K-011 | Pendiente: laboratorio planificado (F4) |
| CKAD-AOM-5 | Depuración en Kubernetes | K-030, K-033 | Pendiente: laboratorio planificado (F4) |
| CKAD-AEC-1 | Recursos que extienden Kubernetes (CRD, operadores) | K-034 | Pendiente: laboratorio planificado (F10) |
| CKAD-AEC-2 | Autenticación, autorización y control de admisión | K-024, K-035 | Pendiente: laboratorio planificado (F4,10) |
| CKAD-AEC-3 | Requests, limits y cuotas | K-013 | Pendiente: laboratorio planificado (F4) |
| CKAD-AEC-4 | ConfigMaps | K-009 | Pendiente: laboratorio planificado (F4) |
| CKAD-AEC-5 | Crear y consumir Secrets | K-010 | Pendiente: laboratorio planificado (F4) |
| CKAD-AEC-6 | ServiceAccounts | K-023 | Pendiente: laboratorio planificado (F4) |
| CKAD-AEC-7 | Seguridad de aplicaciones (securityContext, capabilities) | D-020, K-025 | Pendiente: laboratorio planificado (F3,4) |
| CKAD-SNW-1 | NetworkPolicies básicas | K-021 | Pendiente: laboratorio planificado (F4) |
| CKAD-SNW-2 | Exponer y diagnosticar acceso a aplicaciones con Services | K-008 | Pendiente: laboratorio planificado (F4) |
| CKAD-SNW-3 | Reglas de Ingress | K-019 | Pendiente: laboratorio planificado (F4) |

### CKS

| Competencia | Descripción (parafraseada) | Conceptos | Estado |
|---|---|---|---|
| CKS-SET-1 | NetworkPolicies para restringir acceso a nivel de clúster | K-021 | Pendiente: laboratorio planificado (F4) |
| CKS-SET-2 | Benchmark CIS para revisar componentes (etcd, kubelet, kubedns, kubeapi) | S-009 | Pendiente: laboratorio planificado (F11) |
| CKS-SET-3 | Ingress con TLS | S-010 | Pendiente: laboratorio planificado (F11) |
| CKS-SET-4 | Proteger metadatos y endpoints de nodos | S-011 | Pendiente: laboratorio planificado (F11) |
| CKS-SET-5 | Verificar binarios de la plataforma antes de desplegar | S-012 | Pendiente: laboratorio planificado (F11) |
| CKS-HAR-1 | RBAC para minimizar exposición | S-013 | Pendiente: laboratorio planificado (F11) |
| CKS-HAR-2 | Cuidado con ServiceAccounts (desactivar default, mínimo privilegio) | S-013 | Pendiente: laboratorio planificado (F11) |
| CKS-HAR-3 | Restringir acceso a la API de Kubernetes | S-014 | Pendiente: laboratorio planificado (F11) |
| CKS-HAR-4 | Actualizar Kubernetes para evitar vulnerabilidades | K-042, S-025 | Pendiente: laboratorio planificado (F11) |
| CKS-SYS-1 | Minimizar la huella del SO anfitrión | S-015 | Pendiente: laboratorio planificado (F11) |
| CKS-SYS-2 | Identidad y acceso de mínimo privilegio | S-001 | Pendiente: laboratorio planificado (F11) |
| CKS-SYS-3 | Minimizar el acceso externo a la red | S-015 | Pendiente: laboratorio planificado (F11) |
| CKS-SYS-4 | Herramientas de endurecimiento del kernel (AppArmor, seccomp) | S-016, S-017 | Pendiente: laboratorio planificado (F11) |
| CKS-MIC-1 | Pod Security Standards apropiados | S-007 | Pendiente: laboratorio planificado (F11) |
| CKS-MIC-2 | Gestionar Secrets de Kubernetes | S-008 | Pendiente: laboratorio planificado (F11) |
| CKS-MIC-3 | Técnicas de aislamiento (multi-tenancy, contenedores sandbox) | S-018, S-019 | Pendiente: laboratorio planificado (F11) |
| CKS-MIC-4 | Cifrado Pod a Pod (Cilium, Istio) | S-020 | Pendiente: sin laboratorio viable |
| CKS-SUP-1 | Minimizar la imagen base | D-011, S-002 | Pendiente: laboratorio planificado (F3,11) |
| CKS-SUP-2 | Entender la cadena de suministro (SBOM, CI/CD, repositorios de artefactos) | D-014, G-003, G-005, S-003 | Pendiente: laboratorio planificado (F3,8,11) |
| CKS-SUP-3 | Asegurar la cadena (registros permitidos, firmar y validar artefactos) | H-008, G-005, S-004, S-005 | Pendiente: laboratorio planificado (F5,8,11) |
| CKS-SUP-4 | Análisis estático de cargas e imágenes (Kubesec, KubeLinter) | S-002, S-006 | Pendiente: laboratorio planificado (F11) |
| CKS-RUN-1 | Análisis de comportamiento para detectar actividad maliciosa | S-023 | Pendiente: sin laboratorio viable |
| CKS-RUN-2 | Detectar amenazas en infraestructura, apps, redes, datos, usuarios y cargas | S-023, S-024 | Pendiente: laboratorio planificado (F11) |
| CKS-RUN-3 | Investigar fases de ataque y actores maliciosos | S-024 | Pendiente: laboratorio planificado (F11) |
| CKS-RUN-4 | Inmutabilidad de contenedores en ejecución | D-020, S-022 | Pendiente: laboratorio planificado (F3,11) |
| CKS-RUN-5 | Logs de auditoría de Kubernetes para monitorizar acceso | S-021 | Pendiente: laboratorio planificado (F11) |

### TA

| Competencia | Descripción (parafraseada) | Conceptos | Estado |
|---|---|---|---|
| TA-1a | Qué es IaC | T-001 | Pendiente: laboratorio planificado (F6) |
| TA-1b | Ventajas de los patrones IaC | T-001 | Pendiente: laboratorio planificado (F6) |
| TA-1c | Flujos multicloud, híbridos y agnósticos de servicio | T-013 | Pendiente: laboratorio planificado (F6) |
| TA-2a | Instalar y versionar proveedores | T-004 | Pendiente: laboratorio planificado (F6) |
| TA-2b | Cómo funcionan los proveedores | T-004 | Pendiente: laboratorio planificado (F6) |
| TA-2c | Configurar múltiples proveedores | T-013 | Pendiente: laboratorio planificado (F6) |
| TA-2d | Uso y gestión del estado | T-012 | Pendiente: laboratorio planificado (F6) |
| TA-3a | El flujo de trabajo de Terraform | T-002 | Pendiente: laboratorio planificado (F6) |
| TA-3b | Inicializar un directorio | T-002 | Pendiente: laboratorio planificado (F6) |
| TA-3c | Validar configuración | T-003 | Pendiente: laboratorio planificado (F6) |
| TA-3d | Generar y revisar planes | T-002 | Pendiente: laboratorio planificado (F6) |
| TA-3e | Aplicar cambios | T-002 | Pendiente: laboratorio planificado (F6) |
| TA-3f | Destruir infraestructura | T-002 | Pendiente: laboratorio planificado (F6) |
| TA-3g | Formato y estilo | T-003 | Pendiente: laboratorio planificado (F6) |
| TA-4a | Bloques resource vs data | T-006 | Pendiente: laboratorio planificado (F6) |
| TA-4b | Atributos y referencias entre recursos | T-006 | Pendiente: laboratorio planificado (F6) |
| TA-4c | Variables y outputs | T-005 | Pendiente: laboratorio planificado (F6) |
| TA-4d | Tipos complejos | T-008 | Pendiente: laboratorio planificado (F6) |
| TA-4e | Expresiones y funciones | T-009 | Pendiente: laboratorio planificado (F6) |
| TA-4f | Dependencias | T-007 | Pendiente: laboratorio planificado (F6) |
| TA-4g | Condiciones personalizadas | T-010 | Pendiente: laboratorio planificado (F6) |
| TA-4h | Datos sensibles, incluido Vault | T-011, T-022 | Pendiente: laboratorio planificado (F6) |
| TA-5a | Orígenes de módulos | T-014 | Pendiente: laboratorio planificado (F6) |
| TA-5b | Alcance de variables en módulos | T-014 | Pendiente: laboratorio planificado (F6) |
| TA-5c | Usar módulos | T-014 | Pendiente: laboratorio planificado (F6) |
| TA-5d | Versiones de módulos | T-015 | Pendiente: laboratorio planificado (F6) |
| TA-6a | Backend local | T-012 | Pendiente: laboratorio planificado (F6) |
| TA-6b | Bloqueo de estado | T-016 | Pendiente: laboratorio planificado (F6) |
| TA-6c | Estado remoto con bloque backend | T-016 | Pendiente: laboratorio planificado (F6) |
| TA-6d | Deriva y estado | T-017 | Pendiente: laboratorio planificado (F6) |
| TA-7a | Importar infraestructura existente | T-018 | Pendiente: laboratorio planificado (F6) |
| TA-7b | Inspeccionar estado con la CLI | T-012 | Pendiente: laboratorio planificado (F6) |
| TA-7c | Logging detallado | T-019 | Pendiente: laboratorio planificado (F6) |
| TA-8a | Crear infraestructura con HCP Terraform | T-024 | Pendiente: sin laboratorio viable |
| TA-8b | Colaboración y gobernanza en HCP Terraform | T-024 | Pendiente: sin laboratorio viable |
| TA-8c | Workspaces y proyectos de HCP Terraform | T-024 | Pendiente: sin laboratorio viable |
| TA-8d | Integraciones de HCP Terraform | T-024 | Pendiente: sin laboratorio viable |

## Conceptos por ruta

Columnas: **N** = nivel (0 Fundamentos … 4 Master). **Modos**: E = emulado web, C = Codespaces, L = local.


### Prerrequisitos: Linux, redes, Git y YAML

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| P-001 | Qué es una terminal, el prompt y un comando | 0 | — | `prereq-001-terminal` | E C L | [doc](https://www.gnu.org/software/bash/manual/bash.html) | — | Pendiente: planificado F2 |
| P-002 | Navegar el sistema de archivos (pwd, ls, cd, rutas) | 0 | P-001 | `prereq-002-navegar` | E C L | [doc](https://man7.org/linux/man-pages/man1/ls.1.html) | — | Pendiente: planificado F2 |
| P-003 | Crear, copiar, mover y borrar archivos y directorios | 0 | P-002 | `prereq-003-archivos` | E C L | [doc](https://man7.org/linux/man-pages/man1/cp.1.html) | — | Pendiente: planificado F2 |
| P-004 | Leer y editar archivos (cat, less, nano) | 0 | P-003 | `prereq-004-editar` | E C L | [doc](https://man7.org/linux/man-pages/man1/cat.1.html) | — | Pendiente: planificado F2 |
| P-005 | Pipes, redirección y grep | 0 | P-004 | `prereq-005-pipes` | E C L | [doc](https://www.gnu.org/software/bash/manual/bash.html) | — | Pendiente: planificado F2 |
| P-020 | Direcciones IP, puertos y localhost | 0 | P-001 | `prereq-020-ip-puertos` | E C L | [doc](https://www.rfc-editor.org/rfc/rfc791) | — | Pendiente: planificado F2 |
| P-030 | Control de versiones: init, add, commit | 0 | P-003 | `prereq-030-git-commit` | E C L | [doc](https://git-scm.com/book/es/v2) | — | Pendiente: planificado F2 |
| P-040 | YAML: mapas, listas, escalares e indentación | 0 | P-004 | `prereq-040-yaml` | E C L | [doc](https://yaml.org/spec/1.2.2/) | — | Pendiente: planificado F2 |
| P-006 | Permisos y propietarios (chmod, chown) | 1 | P-003 | `prereq-006-permisos` | E C L | [doc](https://man7.org/linux/man-pages/man1/chmod.1.html) | — | Pendiente: planificado F2 |
| P-007 | Usuarios, grupos y sudo | 1 | P-006 | `prereq-007-usuarios` | E C L | [doc](https://man7.org/linux/man-pages/man8/useradd.8.html) | — | Pendiente: planificado F2 |
| P-008 | Procesos y señales (ps, kill, top) | 1 | P-005 | `prereq-008-procesos` | E C L | [doc](https://man7.org/linux/man-pages/man1/ps.1.html) | — | Pendiente: planificado F2 |
| P-009 | Variables de entorno y PATH | 1 | P-005 | `prereq-009-entorno` | E C L | [doc](https://www.gnu.org/software/bash/manual/bash.html) | — | Pendiente: planificado F2 |
| P-010 | Paquetes del sistema (apt) — En E se simula el repositorio de paquetes | 1 | P-007 | `prereq-010-paquetes` | E C L | [doc](https://manpages.debian.org/stable/apt/apt.8.en.html) | — | Pendiente: planificado F2 |
| P-021 | DNS: resolución de nombres (dig, nslookup) | 1 | P-020 | `prereq-021-dns` | E C L | [doc](https://www.rfc-editor.org/rfc/rfc1035) | — | Pendiente: planificado F2 |
| P-022 | HTTP con curl (métodos, códigos, cabeceras) | 1 | P-020 | `prereq-022-http` | E C L | [doc](https://developer.mozilla.org/es/docs/Web/HTTP) | — | Pendiente: planificado F2 |
| P-023 | TCP vs UDP y sockets en escucha (ss) | 1 | P-020 | `prereq-023-tcp-udp` | E C L | [doc](https://man7.org/linux/man-pages/man8/ss.8.html) | — | Pendiente: planificado F2 |
| P-031 | Historial y diferencias (status, log, diff) | 1 | P-030 | `prereq-031-git-log` | E C L | [doc](https://git-scm.com/docs/git-log) | — | Pendiente: planificado F2 |
| P-032 | Ramas y fusiones (branch, switch, merge) | 1 | P-031 | `prereq-032-git-ramas` | E C L | [doc](https://git-scm.com/docs/git-merge) | — | Pendiente: planificado F2 |
| P-033 | Remotos, push, pull y pull requests — En E el remoto es simulado | 1 | P-032 | `prereq-033-git-remotos` | E C L | [doc](https://git-scm.com/docs/git-push) | — | Pendiente: planificado F2 |
| P-035 | .gitignore y no versionar secretos | 1 | P-030 | `prereq-035-gitignore` | E C L | [doc](https://git-scm.com/docs/gitignore) | — | Pendiente: planificado F2 |
| P-041 | YAML multidocumento, bloques literales y anclas | 1 | P-040 | `prereq-041-yaml-avanzado` | E C L | [doc](https://yaml.org/spec/1.2.2/) | — | Pendiente: planificado F2 |
| P-042 | JSON y consultas con jq | 1 | P-040 | `prereq-042-json-jq` | E C L | [doc](https://jqlang.org/manual/) | — | Pendiente: planificado F2 |
| P-011 | systemd y journalctl | 2 | P-008 | `prereq-011-systemd` | C L | [doc](https://www.freedesktop.org/software/systemd/man/latest/systemctl.html) | CKA-TS-1 | Pendiente: planificado F2 |
| P-012 | Namespaces y cgroups de Linux (la base de los contenedores) | 2 | P-008 | `prereq-012-namespaces-cgroups` | C L | [doc](https://man7.org/linux/man-pages/man7/namespaces.7.html) | — | Pendiente: planificado F2 |
| P-013 | Scripts de shell (condicionales, bucles, códigos de salida) | 2 | P-009 | `prereq-013-scripts` | E C L | [doc](https://www.gnu.org/software/bash/manual/bash.html) | — | Pendiente: planificado F2 |
| P-024 | NAT, rutas y puentes (base de las redes de contenedores) | 2 | P-023 | `prereq-024-nat` | C L | [doc](https://man7.org/linux/man-pages/man8/ip.8.html) | — | Pendiente: planificado F2 |
| P-025 | TLS y certificados (openssl) | 2 | P-022 | `prereq-025-tls` | C L | [doc](https://www.rfc-editor.org/rfc/rfc8446) | — | Pendiente: planificado F2 |
| P-026 | Cortafuegos básico (nftables) | 2 | P-024 | `prereq-026-firewall` | C L | [doc](https://wiki.nftables.org/) | — | Pendiente: planificado F2 |
| P-034 | Conflictos de fusión y rebase | 2 | P-032 | `prereq-034-git-conflictos` | E C L | [doc](https://git-scm.com/docs/git-rebase) | — | Pendiente: planificado F2 |

### Docker y Compose

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| C-001 | Compose: servicios, puertos, up y down | 1 | D-004, P-040 | `compose-001-primer-stack` | E C L | [doc](https://docs.docker.com/compose/) | — | Pendiente: planificado F3 |
| D-001 | Contenedor vs máquina virtual vs proceso | 1 | P-008 | `docker-000-que-es` | E C L | [doc](https://docs.docker.com/get-started/docker-overview/) | — | Pendiente: planificado F3 |
| D-002 | Ejecutar, listar, detener y eliminar contenedores | 1 | D-001, P-020 | `docker-001-primer-contenedor` | E C L | [doc](https://docs.docker.com/reference/cli/docker/container/run/) | — | **Construido** (F1) |
| D-003 | Imágenes: pull, tags, registros y digests | 1 | D-002 | `docker-002-imagenes` | E C L | [doc](https://docs.docker.com/get-started/docker-concepts/the-basics/what-is-an-image/) | — | Pendiente: planificado F3 |
| D-004 | Publicar puertos | 1 | D-002, P-020 | `docker-001-primer-contenedor` | E C L | [doc](https://docs.docker.com/engine/network/) | — | **Construido** (F1) |
| D-005 | logs, exec e inspect | 1 | D-002 | `docker-003-logs-exec` | E C L | [doc](https://docs.docker.com/reference/cli/docker/container/logs/) | — | Pendiente: planificado F3 |
| D-006 | Variables de entorno y configuración | 1 | D-002, P-009 | `docker-004-env` | E C L | [doc](https://docs.docker.com/reference/cli/docker/container/run/) | — | Pendiente: planificado F3 |
| D-007 | Volúmenes y bind mounts | 1 | D-002 | `docker-005-volumenes` | E C L | [doc](https://docs.docker.com/engine/storage/volumes/) | — | Pendiente: planificado F3 |
| D-009 | Dockerfile: instrucciones básicas y build | 1 | D-003 | `docker-010-dockerfile` | E C L | [doc](https://docs.docker.com/reference/dockerfile/) | CKAD-ADB-1 | Pendiente: planificado F3 |
| C-002 | Compose: redes, volúmenes y depends_on con healthcheck | 2 | C-001, D-007, D-008, D-012 | `compose-002-dependencias` | E C L | [doc](https://docs.docker.com/reference/compose-file/) | — | Pendiente: planificado F3 |
| C-003 | Compose: variables, .env y perfiles | 2 | C-001 | `compose-003-env-perfiles` | E C L | [doc](https://docs.docker.com/reference/compose-file/) | — | Pendiente: planificado F3 |
| D-008 | Redes bridge definidas por el usuario y DNS interno | 2 | D-004, P-021 | `docker-006-redes` | E C L | [doc](https://docs.docker.com/engine/network/) | — | Pendiente: planificado F3 |
| D-010 | Capas y caché de build | 2 | D-009 | `docker-011-cache` | E C L | [doc](https://docs.docker.com/build/cache/) | CKAD-ADB-1 | Pendiente: planificado F3 |
| D-011 | Multi-stage e imágenes mínimas | 2 | D-010 | `docker-012-multistage` | E C L | [doc](https://docs.docker.com/build/building/multi-stage/) | CKAD-ADB-1, CKS-SUP-1 | Pendiente: planificado F3 |
| D-012 | HEALTHCHECK y políticas de reinicio | 2 | D-009 | `docker-013-salud` | E C L | [doc](https://docs.docker.com/reference/dockerfile/) | — | Pendiente: planificado F3 |
| D-013 | Límites de CPU y memoria | 2 | D-002 | `docker-014-limites` | E C L | [doc](https://docs.docker.com/engine/containers/resource_constraints/) | — | Pendiente: planificado F3 |
| D-014 | Registro local: push y pull | 2 | D-003 | `docker-015-registro` | C L | [doc](https://docs.docker.com/reference/cli/docker/image/push/) | CKS-SUP-2 | Pendiente: planificado F3 |
| D-015 | Rompe y arregla: contenedor que no arranca | 2 | D-005, D-012 | `docker-016-rompe-arregla` | E C L | [doc](https://docs.docker.com/reference/cli/docker/container/logs/) | — | Pendiente: planificado F3 |
| D-020 | Usuario no root, sistema de archivos de solo lectura y cap-drop | 2 | D-009 | `docker-020-endurecer` | E C L | [doc](https://docs.docker.com/engine/security/) | CKAD-AEC-7, CKS-RUN-4 | Pendiente: planificado F3 |
| D-021 | Secretos de build (BuildKit) sin filtrarlos en capas | 3 | D-011 | `docker-021-build-secrets` | C L | [doc](https://docs.docker.com/build/building/secrets/) | — | Pendiente: planificado F3 |
| D-022 | Builds multiplataforma con buildx | 3 | D-011 | `docker-022-multiplataforma` | C L | [doc](https://docs.docker.com/build/building/multi-platform/) | — | Pendiente: planificado F3 |
| D-023 | Docker en modo rootless — Solo Linux nativo | 3 | D-020, P-012 | `docker-023-rootless` | L | [doc](https://docs.docker.com/engine/security/rootless/) | — | Pendiente: planificado F3 |

### Kubernetes

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| K-001 | Arquitectura: plano de control, nodos y API | 1 | D-001 | `k8s-000-arquitectura` | E C L | [doc](https://kubernetes.io/docs/concepts/architecture/) | — | Pendiente: planificado F4 |
| K-002 | kubectl: get, describe, explain y salida -o | 1 | K-001, P-042 | `k8s-001-kubectl` | E C L | [doc](https://kubernetes.io/docs/reference/kubectl/) | CKAD-AOM-3 | Pendiente: planificado F4 |
| K-003 | Pods | 1 | K-002, D-002 | `k8s-002-primer-pod` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/pods/) | CKAD-ADB-2 | Pendiente: planificado F4 |
| K-004 | Namespaces | 1 | K-002 | `k8s-003-namespaces` | E C L | [doc](https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/) | — | Pendiente: planificado F4 |
| K-005 | Labels, selectores y anotaciones | 1 | K-003 | `k8s-004-labels` | E C L | [doc](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/) | — | Pendiente: planificado F4 |
| K-006 | Deployments y ReplicaSets (réplicas y autorreparación) | 1 | K-005 | `k8s-010-deployment` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/) | CKA-WS-4, CKAD-ADB-2 | **Construido** (F1) |
| K-007 | Rolling update y rollback | 1 | K-006 | `k8s-011-rollout` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/) | CKA-WS-1, CKAD-ADP-2 | Pendiente: planificado F4 |
| K-008 | Services ClusterIP y NodePort; endpoints — LoadBalancer en kind requiere cloud-provider-kind; se evalúa en F4 | 1 | K-006, P-020 | `k8s-012-services` | E C L | [doc](https://kubernetes.io/docs/concepts/services-networking/service/) | CKA-SN-3, CKAD-SNW-2 | Pendiente: planificado F4 |
| K-009 | ConfigMaps | 1 | K-003 | `k8s-013-configmap` | E C L | [doc](https://kubernetes.io/docs/concepts/configuration/configmap/) | CKA-WS-2, CKAD-AEC-4 | Pendiente: planificado F4 |
| K-010 | Secrets | 1 | K-009 | `k8s-014-secrets` | E C L | [doc](https://kubernetes.io/docs/concepts/configuration/secret/) | CKA-WS-2, CKAD-AEC-5 | Pendiente: planificado F4 |
| K-011 | Logs de contenedores (logs, --previous, -c) | 1 | K-003 | `k8s-015-logs` | E C L | [doc](https://kubernetes.io/docs/concepts/cluster-administration/logging/) | CKA-TS-4, CKAD-AOM-4 | Pendiente: planificado F4 |
| K-012 | Sondas liveness, readiness y startup | 2 | K-006 | `k8s-020-sondas` | E C L | [doc](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/) | CKAD-AOM-2, CKA-WS-4 | Pendiente: planificado F4 |
| K-013 | Requests, limits, LimitRange y ResourceQuota | 2 | K-006 | `k8s-021-recursos` | E C L | [doc](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/) | CKAD-AEC-3, CKA-WS-5 | Pendiente: planificado F4 |
| K-014 | Jobs y CronJobs | 2 | K-003 | `k8s-022-jobs` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/controllers/job/) | CKAD-ADB-2 | Pendiente: planificado F4 |
| K-015 | DaemonSet y StatefulSet | 2 | K-006 | `k8s-023-daemonset-statefulset` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/) | CKAD-ADB-2 | Pendiente: planificado F4 |
| K-016 | Pods multicontenedor: init y sidecar | 2 | K-003 | `k8s-024-multicontenedor` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/) | CKAD-ADB-3 | Pendiente: planificado F4 |
| K-017 | Volúmenes efímeros (emptyDir) y proyectados | 2 | K-016 | `k8s-025-volumenes` | E C L | [doc](https://kubernetes.io/docs/concepts/storage/volumes/) | CKAD-ADB-4 | Pendiente: planificado F4 |
| K-018 | PV, PVC, StorageClass, modos de acceso y reclaim — E emula el binding PV/PVC, no la escritura real a disco | 2 | K-017 | `k8s-026-pv-pvc` | E C L | [doc](https://kubernetes.io/docs/concepts/storage/persistent-volumes/) | CKA-ST-1, CKA-ST-2, CKA-ST-3, CKAD-ADB-4 | Pendiente: planificado F4 |
| K-019 | Ingress y controlador Ingress | 2 | K-008 | `k8s-027-ingress` | C L | [doc](https://kubernetes.io/docs/concepts/services-networking/ingress/) | CKA-SN-5, CKAD-SNW-3 | Pendiente: planificado F4 |
| K-020 | Gateway API | 2 | K-019 | `k8s-028-gateway` | C L | [doc](https://kubernetes.io/docs/concepts/services-networking/gateway/) | CKA-SN-4 | Pendiente: planificado F4 |
| K-021 | NetworkPolicies — Verificar en CI que el CNI por defecto de kind aplique las políticas; si no, instalar un CNI que lo haga | 2 | K-008 | `k8s-029-netpol` | E C L | [doc](https://kubernetes.io/docs/concepts/services-networking/network-policies/) | CKA-SN-2, CKAD-SNW-1, CKS-SET-1 | Pendiente: planificado F4 |
| K-022 | Conectividad entre Pods y DNS de Services (CoreDNS) | 2 | K-008, P-021 | `k8s-030-dns` | E C L | [doc](https://kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/) | CKA-SN-1, CKA-SN-6, CKA-TS-5 | Pendiente: planificado F4 |
| K-023 | ServiceAccounts | 2 | K-003 | `k8s-031-serviceaccounts` | E C L | [doc](https://kubernetes.io/docs/concepts/security/service-accounts/) | CKAD-AEC-6 | Pendiente: planificado F4 |
| K-024 | RBAC: Role, ClusterRole y bindings | 2 | K-023 | `k8s-032-rbac` | E C L | [doc](https://kubernetes.io/docs/reference/access-authn-authz/rbac/) | CKA-CA-1, CKAD-AEC-2 | Pendiente: planificado F4 |
| K-025 | securityContext y capabilities | 2 | K-003, D-020 | `k8s-033-securitycontext` | E C L | [doc](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/) | CKAD-AEC-7 | Pendiente: planificado F4 |
| K-026 | Planificación: nodeSelector, afinidad, taints y tolerations — C/L necesitan kind multinodo; se declara RAM | 2 | K-006 | `k8s-034-scheduling` | E C L | [doc](https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/) | CKA-WS-5 | Pendiente: planificado F4 |
| K-027 | Autoescalado HPA con metrics-server | 2 | K-013 | `k8s-035-hpa` | C L | [doc](https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/) | CKA-WS-3 | Pendiente: planificado F4 |
| K-028 | Kustomize — Modo E a evaluar según el tamaño del WASM | 2 | K-006 | `k8s-036-kustomize` | C L | [doc](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/) | CKA-CA-6, CKAD-ADP-4 | Pendiente: planificado F4 |
| K-029 | Estrategias blue/green y canary con labels y Services | 2 | K-008 | `k8s-037-bluegreen-canary` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/) | CKAD-ADP-1 | Pendiente: planificado F4 |
| K-030 | Depuración: events, describe, kubectl debug y contenedores efímeros | 2 | K-011 | `k8s-038-debug` | E C L | [doc](https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/) | CKAD-AOM-5, CKA-TS-5 | Pendiente: planificado F4 |
| K-031 | Deprecaciones de API | 2 | K-002 | `k8s-039-deprecaciones` | E C L | [doc](https://kubernetes.io/docs/reference/using-api/deprecation-guide/) | CKAD-AOM-1 | Pendiente: planificado F4 |
| K-032 | Monitorizar recursos con kubectl top y metrics-server | 2 | K-027 | `k8s-040-top` | C L | [doc](https://kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/) | CKA-TS-3, CKAD-AOM-3 | Pendiente: planificado F4 |
| K-033 | Rompe y arregla: ImagePullBackOff y CrashLoopBackOff | 2 | K-030 | `k8s-041-rompe-arregla` | E C L | [doc](https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/) | CKAD-AOM-5 | Pendiente: planificado F4 |
| K-034 | CRDs y operadores | 3 | K-024 | `k8s-050-crd-operadores` | C L | [doc](https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/) | CKA-CA-8, CKAD-AEC-1 | Pendiente: planificado F10 |
| K-035 | Control de admisión: PSA y ValidatingAdmissionPolicy | 3 | K-024 | `k8s-051-admision` | C L | [doc](https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers/) | CKAD-AEC-2 | Pendiente: planificado F10 |
| K-036 | Interfaces de extensión CNI, CSI y CRI (crictl en el nodo) | 3 | K-001 | `k8s-052-cni-csi-cri` | C L | [doc](https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/network-plugins/) | CKA-CA-7 | Pendiente: planificado F10 |
| K-037 | Plano de control como pods estáticos: diagnóstico | 3 | K-001, P-011 | `k8s-053-plano-control` | C L | [doc](https://kubernetes.io/docs/tasks/configure-pod-container/static-pod/) | CKA-TS-2 | Pendiente: planificado F10 |
| K-038 | Diagnóstico de nodos y kubelet | 3 | K-037 | `k8s-054-kubelet` | C L | [doc](https://kubernetes.io/docs/tasks/debug/debug-cluster/) | CKA-TS-1 | Pendiente: planificado F10 |
| K-039 | Backup y restauración de etcd | 3 | K-037 | `k8s-055-etcd` | C L | [doc](https://kubernetes.io/docs/tasks/administer-cluster/configure-upgrade-etcd/) | CKA-CA-4 | Pendiente: planificado F10 |
| K-040 | Instalar componentes del clúster con Helm y Kustomize | 3 | K-028, H-001 | `k8s-056-componentes` | C L | [doc](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/) | CKA-CA-6 | Pendiente: planificado F10 |
| K-041 | Preparar infraestructura e instalar un clúster con kubeadm desde cero — kind usa kubeadm por dentro, pero no deja practicar init/join desde cero. Opción a evaluar: VMs locales (Lima o Multipass); con 8 GB queda justo | 3 | K-037, P-024 | — | — | [doc](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/create-cluster-kubeadm/) | CKA-CA-2, CKA-CA-3 | **Pendiente**: sin laboratorio viable |
| K-042 | Actualizar un clúster con kubeadm — Mismo bloqueo que K-041; kind no actualiza en caliente | 3 | K-041 | — | — | [doc](https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/) | CKA-CA-4, CKS-HAR-4 | **Pendiente**: sin laboratorio viable |
| K-043 | Plano de control en alta disponibilidad (kind con 3 control-planes) — Medir la RAM real en CI antes de confirmarlo | 4 | K-037 | `k8s-060-ha` | L | [doc](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/high-availability/) | CKA-CA-5 | Pendiente: planificado F10 |

### Helm

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| H-001 | Charts: install, list, status y uninstall — E emula el ciclo de releases sobre manifiestos pre-renderizados; no emula plantillas | 1 | K-006 | `helm-001-install` | E C L | [doc](https://helm.sh/docs/intro/using_helm/) | CKAD-ADP-3, CKA-CA-6 | Pendiente: planificado F5 |
| H-002 | Values y --set; upgrade y rollback | 1 | H-001 | `helm-002-values-rollback` | E C L | [doc](https://helm.sh/docs/intro/using_helm/) | CKAD-ADP-3 | Pendiente: planificado F5 |
| H-003 | Crear un chart: templates, _helpers y values.yaml | 2 | H-002 | `helm-010-crear-chart` | C L | [doc](https://helm.sh/docs/chart_template_guide/) | — | Pendiente: planificado F5 |
| H-004 | Dependencias de chart | 2 | H-003 | `helm-011-dependencias` | C L | [doc](https://helm.sh/docs/topics/charts/) | — | Pendiente: planificado F5 |
| H-005 | Hooks y pruebas de chart | 2 | H-003 | `helm-012-hooks-tests` | C L | [doc](https://helm.sh/docs/topics/charts_hooks/) | — | Pendiente: planificado F5 |
| H-006 | lint, template y depuración de charts | 2 | H-003 | `helm-013-lint` | C L | [doc](https://helm.sh/docs/chart_best_practices/) | — | Pendiente: planificado F5 |
| H-007 | Registros OCI: push y pull a un registro local | 3 | H-003, D-014 | `helm-020-oci` | C L | [doc](https://helm.sh/docs/topics/registries/) | — | Pendiente: planificado F5 |
| H-008 | Firma y procedencia de charts | 3 | H-007 | `helm-021-provenance` | C L | [doc](https://helm.sh/docs/topics/provenance/) | CKS-SUP-3 | Pendiente: planificado F5 |
| H-009 | Helm 4: server-side apply y post-renderers como plugins | 3 | H-003 | `helm-022-helm4` | C L | [doc](https://helm.sh/docs/overview/) | — | Pendiente: planificado F5 |

### OpenTofu / Terraform

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| T-001 | Qué es IaC y sus ventajas | 1 | P-005 | `iac-000-que-es` | E C L | [doc](https://opentofu.org/docs/intro/) | TA-1a, TA-1b | Pendiente: planificado F6 |
| T-002 | Flujo init, plan, apply y destroy (proveedores local y random) | 1 | T-001 | `iac-001-flujo` | E C L | [doc](https://opentofu.org/docs/cli/) | TA-3a, TA-3b, TA-3d, TA-3e, TA-3f | Pendiente: planificado F6 |
| T-003 | fmt y validate | 1 | T-002 | `iac-002-fmt-validate` | E C L | [doc](https://opentofu.org/docs/cli/commands/fmt/) | TA-3c, TA-3g | Pendiente: planificado F6 |
| T-004 | Proveedores: instalación, versiones y lock file | 1 | T-002 | `iac-003-proveedores` | E C L | [doc](https://opentofu.org/docs/language/providers/) | TA-2a, TA-2b | Pendiente: planificado F6 |
| T-005 | Variables y outputs | 1 | T-002 | `iac-004-variables` | E C L | [doc](https://opentofu.org/docs/language/values/variables/) | TA-4c | Pendiente: planificado F6 |
| T-006 | resource vs data; atributos y referencias | 2 | T-005 | `iac-010-data-referencias` | E C L | [doc](https://opentofu.org/docs/language/data-sources/) | TA-4a, TA-4b | Pendiente: planificado F6 |
| T-007 | Dependencias implícitas y depends_on | 2 | T-006 | `iac-011-dependencias` | E C L | [doc](https://opentofu.org/docs/language/meta-arguments/depends_on/) | TA-4f | Pendiente: planificado F6 |
| T-008 | count, for_each y tipos complejos | 2 | T-005 | `iac-012-for-each` | E C L | [doc](https://opentofu.org/docs/language/meta-arguments/for_each/) | TA-4d | Pendiente: planificado F6 |
| T-009 | Expresiones y funciones | 2 | T-008 | `iac-013-funciones` | E C L | [doc](https://opentofu.org/docs/language/functions/) | TA-4e | Pendiente: planificado F6 |
| T-010 | Validación de variables y pre/postcondiciones | 2 | T-009 | `iac-014-condiciones` | E C L | [doc](https://opentofu.org/docs/language/expressions/custom-conditions/) | TA-4g | Pendiente: planificado F6 |
| T-011 | Valores sensibles — Cubre la parte de valores sensibles de TA-4h; Vault va en T-022 | 2 | T-005 | `iac-015-sensibles` | E C L | [doc](https://opentofu.org/docs/language/values/variables/) | TA-4h | Pendiente: planificado F6 |
| T-012 | Estado: backend local, state list y state show | 2 | T-002 | `iac-016-estado` | E C L | [doc](https://opentofu.org/docs/language/state/) | TA-2d, TA-6a, TA-7b | Pendiente: planificado F6 |
| T-013 | Varios proveedores y alias (Docker + Kubernetes) | 2 | T-004, K-006, D-002 | `iac-017-multi-proveedor` | C L | [doc](https://opentofu.org/docs/language/providers/configuration/) | TA-2c, TA-1c | Pendiente: planificado F6 |
| T-014 | Módulos locales: entradas, salidas y alcance | 2 | T-005 | `iac-018-modulos` | E C L | [doc](https://opentofu.org/docs/language/modules/) | TA-5a, TA-5b, TA-5c | Pendiente: planificado F6 |
| T-015 | Versionado de módulos (origen git con tags locales) | 3 | T-014, P-032 | `iac-020-modulos-versionados` | C L | [doc](https://opentofu.org/docs/language/modules/sources/) | TA-5d | Pendiente: planificado F6 |
| T-016 | Backend remoto con bloqueo (pg + Postgres desechable) | 3 | T-012 | `iac-021-backend-remoto` | C L | [doc](https://opentofu.org/docs/language/settings/backends/configuration/) | TA-6b, TA-6c | Pendiente: planificado F6 |
| T-017 | Deriva: plan -refresh-only y reconciliación | 3 | T-012 | `iac-022-deriva` | E C L | [doc](https://opentofu.org/docs/cli/commands/plan/) | TA-6d | Pendiente: planificado F6 |
| T-018 | Importar recursos existentes (bloque import y CLI) | 3 | T-012 | `iac-023-import` | C L | [doc](https://opentofu.org/docs/cli/commands/import/) | TA-7a | Pendiente: planificado F6 |
| T-019 | Logging detallado (TF_LOG) y diagnóstico | 3 | T-002 | `iac-024-logs` | C L | [doc](https://opentofu.org/docs/internals/debugging/) | TA-7c | Pendiente: planificado F6 |
| T-020 | Pruebas con tofu test | 3 | T-014 | `iac-025-test` | C L | [doc](https://opentofu.org/docs/cli/commands/test/) | — | Pendiente: planificado F6 |
| T-021 | Cifrado del estado (exclusivo de OpenTofu) — No aplica a Terraform | 3 | T-016 | `iac-026-cifrado-estado` | C L | [doc](https://opentofu.org/docs/language/state/encryption/) | — | Pendiente: planificado F6 |
| T-022 | Secretos con Vault u OpenBao — Vault es BSL. Evaluar OpenBao (MPL-2.0) en contenedor y su compatibilidad con el proveedor de Vault; sin verificar | 3 | T-011 | — | — | [doc](https://developer.hashicorp.com/vault/docs) | TA-4h | **Pendiente**: sin laboratorio viable |
| T-023 | Workspaces de CLI — No son los workspaces de HCP Terraform | 3 | T-012 | `iac-027-workspaces` | E C L | [doc](https://opentofu.org/docs/language/state/workspaces/) | — | Pendiente: planificado F6 |
| T-024 | HCP Terraform: ejecuciones, colaboración, workspaces, proyectos e integraciones — Requiere cuenta HCP (decisión D5). Solo teoría y cuestionario | 3 | T-016 | — | — | [doc](https://developer.hashicorp.com/terraform/cloud-docs) | TA-8a, TA-8b, TA-8c, TA-8d | **Pendiente**: sin laboratorio viable |

### Ansible

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| A-001 | Gestión de configuración: nodo de control y nodos administrados | 1 | P-005 | `ansible-000-que-es` | E C L | [doc](https://docs.ansible.com/ansible/latest/getting_started/index.html) | — | Pendiente: planificado F7 |
| A-002 | Inventario (INI/YAML) y grupos | 1 | A-001, P-040 | `ansible-001-inventario` | E C L | [doc](https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html) | — | Pendiente: planificado F7 |
| A-003 | Comandos ad-hoc (ping, command, setup) | 1 | A-002 | `ansible-002-adhoc` | E C L | [doc](https://docs.ansible.com/ansible/latest/command_guide/intro_adhoc.html) | — | Pendiente: planificado F7 |
| A-004 | Primer playbook: tareas, módulos e idempotencia — E emula un subconjunto de módulos (package, copy, file, service, user) | 1 | A-003 | `ansible-003-playbook` | E C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_intro.html) | — | Pendiente: planificado F7 |
| A-005 | Variables, facts y precedencia | 2 | A-004 | `ansible-010-variables` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_variables.html) | — | Pendiente: planificado F7 |
| A-006 | Handlers | 2 | A-004 | `ansible-011-handlers` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_handlers.html) | — | Pendiente: planificado F7 |
| A-007 | Bucles y condicionales | 2 | A-005 | `ansible-012-bucles` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_loops.html) | — | Pendiente: planificado F7 |
| A-008 | Plantillas Jinja2 | 2 | A-005 | `ansible-013-plantillas` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_templating.html) | — | Pendiente: planificado F7 |
| A-009 | Roles y su estructura | 2 | A-006, A-008 | `ansible-014-roles` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_reuse_roles.html) | — | Pendiente: planificado F7 |
| A-010 | Colecciones (instalación sin conexión desde archivo) | 2 | A-009 | `ansible-015-colecciones` | C L | [doc](https://docs.ansible.com/ansible/latest/collections_guide/index.html) | — | Pendiente: planificado F7 |
| A-011 | Ansible Vault | 2 | A-005 | `ansible-016-vault` | C L | [doc](https://docs.ansible.com/ansible/latest/vault_guide/index.html) | — | Pendiente: planificado F7 |
| A-012 | Modo check, diff y etiquetas | 2 | A-004 | `ansible-017-check-diff` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_checkmode.html) | — | Pendiente: planificado F7 |
| A-013 | Inventario dinámico (plugin de Docker) | 3 | A-010, D-002 | `ansible-020-inventario-dinamico` | C L | [doc](https://docs.ansible.com/ansible/latest/inventory_guide/intro_dynamic_inventory.html) | — | Pendiente: planificado F7 |
| A-014 | Estrategias, forks y rendimiento | 3 | A-009 | `ansible-021-rendimiento` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_strategies.html) | — | Pendiente: planificado F7 |
| A-015 | Rompe y arregla: playbook no idempotente | 3 | A-012 | `ansible-022-rompe-arregla` | C L | [doc](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_intro.html) | — | Pendiente: planificado F7 |
| A-016 | Pruebas de roles con Molecule — Evaluar Molecule con driver de contenedores en F7 | 3 | A-009 | — | — | [doc](https://ansible.readthedocs.io/projects/molecule/) | — | **Pendiente**: sin laboratorio viable |

### CI/CD y GitOps

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| G-001 | Qué es CI/CD: pipelines, etapas y artefactos | 1 | P-033 | `cicd-000-que-es` | E C L | [doc](https://docs.github.com/en/actions) | — | Pendiente: planificado F8 |
| G-002 | Sintaxis de workflows de GitHub Actions — C corre en el fork del jugador; la cuota vigente de Actions se verifica en F8 | 1 | G-001, P-041 | `cicd-001-workflow` | E C | [doc](https://docs.github.com/en/actions) | — | Pendiente: planificado F8 |
| G-003 | Pruebas y build de imagen en CI | 2 | G-002, D-009 | `cicd-010-build-imagen` | C | [doc](https://docs.github.com/en/actions) | CKS-SUP-2 | Pendiente: planificado F8 |
| G-004 | Matrices, caché y artefactos | 2 | G-002 | `cicd-011-matrices` | C | [doc](https://docs.github.com/en/actions) | — | Pendiente: planificado F8 |
| G-005 | Seguridad de pipelines: permisos mínimos, acciones fijadas por SHA y secretos | 2 | G-002 | `cicd-012-seguridad` | E C | [doc](https://docs.github.com/en/actions) | CKS-SUP-2, CKS-SUP-3 | Pendiente: planificado F8 |
| G-006 | Principios de GitOps y reconciliación declarativa | 3 | K-006, P-033 | `gitops-000-principios` | E C L | [doc](https://opengitops.dev/) | — | Pendiente: planificado F8 |
| G-007 | Flux: GitRepository y Kustomization contra un servidor git local | 3 | G-006, K-028 | `gitops-001-flux` | C L | [doc](https://fluxcd.io/flux/concepts/) | — | Pendiente: planificado F8 |
| G-008 | Promoción entre entornos y rollback por Git | 3 | G-007 | `gitops-002-promocion` | C L | [doc](https://fluxcd.io/flux/concepts/) | — | Pendiente: planificado F8 |
| G-009 | Argo CD: aplicaciones y sincronización — Usa más RAM que Flux; medir | 3 | G-006 | `gitops-003-argocd` | C L | [doc](https://argo-cd.readthedocs.io/en/stable/) | — | Pendiente: planificado F8 |
| G-010 | Despliegue progresivo automatizado (canary) — Evaluar Flagger o Argo Rollouts en F8 | 4 | G-008, K-029 | — | — | [doc](https://docs.flagger.app/) | — | **Pendiente**: sin laboratorio viable |

### Observabilidad

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| O-001 | Logs, métricas y trazas | 1 | K-011 | `obs-000-pilares` | E C L | [doc](https://opentelemetry.io/docs/concepts/observability-primer/) | — | Pendiente: planificado F9 |
| O-002 | Prometheus: scraping y targets | 2 | O-001, K-008 | `obs-001-prometheus` | C L | [doc](https://prometheus.io/docs/introduction/overview/) | — | Pendiente: planificado F9 |
| O-003 | PromQL básico — Modo E a evaluar según el tamaño del WASM | 2 | O-002 | `obs-002-promql` | C L | [doc](https://prometheus.io/docs/prometheus/latest/querying/basics/) | — | Pendiente: planificado F9 |
| O-004 | Alertas con Alertmanager | 2 | O-003 | `obs-003-alertas` | C L | [doc](https://prometheus.io/docs/alerting/latest/overview/) | — | Pendiente: planificado F9 |
| O-005 | Dashboards en Grafana — Grafana es AGPL-3.0: se usa como imagen sin redistribuirla | 2 | O-003 | `obs-004-grafana` | C L | [doc](https://grafana.com/docs/grafana/latest/) | — | Pendiente: planificado F9 |
| O-006 | Logs centralizados con Loki — AGPL-3.0, solo como imagen | 3 | O-002 | `obs-010-loki` | C L | [doc](https://grafana.com/docs/loki/latest/) | — | Pendiente: planificado F9 |
| O-007 | OpenTelemetry Collector y trazas | 3 | O-002 | `obs-011-otel` | C L | [doc](https://opentelemetry.io/docs/collector/) | — | Pendiente: planificado F9 |
| O-008 | SLI, SLO y presupuesto de errores | 3 | O-004 | `obs-012-slo` | E C L | [doc](https://sre.google/sre-book/service-level-objectives/) | — | Pendiente: planificado F9 |
| O-009 | Rompe y arregla: de la alerta a la causa raíz | 3 | O-004, K-030 | `obs-013-incidente` | C L | [doc](https://prometheus.io/docs/alerting/latest/overview/) | CKA-TS-3 | Pendiente: planificado F9 |

### Seguridad

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| S-001 | Mínimo privilegio y superficie de ataque | 1 | P-007 | `seg-000-minimo-privilegio` | E C L | [doc](https://kubernetes.io/docs/concepts/security/) | CKS-SYS-2 | Pendiente: planificado F11 |
| S-002 | Escaneo de vulnerabilidades de imágenes (Trivy) | 2 | D-011 | `seg-001-trivy` | C L | [doc](https://trivy.dev/) | CKS-SUP-4, CKS-SUP-1 | Pendiente: planificado F11 |
| S-003 | SBOM con Syft | 2 | S-002 | `seg-002-sbom` | C L | [doc](https://github.com/anchore/syft) | CKS-SUP-2 | Pendiente: planificado F11 |
| S-012 | Verificar binarios (sha256sum y firmas) | 2 | P-005 | `seg-011-verificar-binarios` | E C L | [doc](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/) | CKS-SET-5 | Pendiente: planificado F11 |
| S-004 | Firmar y verificar imágenes con cosign | 3 | S-003, D-014 | `seg-003-cosign` | C L | [doc](https://docs.sigstore.dev/cosign/) | CKS-SUP-3 | Pendiente: planificado F11 |
| S-005 | Registros permitidos con ValidatingAdmissionPolicy | 3 | K-035 | `seg-004-registros-permitidos` | C L | [doc](https://kubernetes.io/docs/reference/access-authn-authz/validating-admission-policy/) | CKS-SUP-3 | Pendiente: planificado F11 |
| S-006 | Análisis estático de manifiestos (Kubesec, KubeLinter) | 3 | K-025 | `seg-005-analisis-estatico` | C L | [doc](https://docs.kubelinter.io/) | CKS-SUP-4 | Pendiente: planificado F11 |
| S-007 | Pod Security Standards y Pod Security Admission | 3 | K-035 | `seg-006-pss` | E C L | [doc](https://kubernetes.io/docs/concepts/security/pod-security-standards/) | CKS-MIC-1 | Pendiente: planificado F11 |
| S-008 | Cifrado de Secrets en reposo | 3 | K-037, K-010 | `seg-007-cifrado-reposo` | C L | [doc](https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/) | CKS-MIC-2 | Pendiente: planificado F11 |
| S-009 | Benchmark CIS con kube-bench | 3 | K-037 | `seg-008-kube-bench` | C L | [doc](https://github.com/aquasecurity/kube-bench) | CKS-SET-2 | Pendiente: planificado F11 |
| S-010 | Ingress con TLS | 3 | K-019, P-025 | `seg-009-ingress-tls` | C L | [doc](https://kubernetes.io/docs/concepts/services-networking/ingress/) | CKS-SET-3 | Pendiente: planificado F11 |
| S-011 | Bloquear acceso a metadatos del nodo con NetworkPolicy de egress — En local no hay servicio de metadatos real; se simula un endpoint en 169.254.169.254 | 3 | K-021 | `seg-010-metadatos` | C L | [doc](https://kubernetes.io/docs/concepts/services-networking/network-policies/) | CKS-SET-4 | Pendiente: planificado F11 |
| S-013 | Endurecer RBAC y ServiceAccounts (automount, SA default) | 3 | K-024 | `seg-012-rbac-sa` | E C L | [doc](https://kubernetes.io/docs/concepts/security/service-accounts/) | CKS-HAR-1, CKS-HAR-2 | Pendiente: planificado F11 |
| S-014 | Restringir acceso a la API de Kubernetes | 3 | K-037 | `seg-013-api` | C L | [doc](https://kubernetes.io/docs/concepts/security/controlling-access/) | CKS-HAR-3 | Pendiente: planificado F11 |
| S-015 | Minimizar huella del SO y acceso de red del host — Parcial: se practica sobre los nodos kind | 3 | P-026 | `seg-014-host` | C L | [doc](https://kubernetes.io/docs/concepts/security/) | CKS-SYS-1, CKS-SYS-3 | Pendiente: planificado F11 |
| S-016 | seccomp | 3 | K-025, P-012 | `seg-015-seccomp` | C L | [doc](https://kubernetes.io/docs/tutorials/security/seccomp/) | CKS-SYS-4 | Pendiente: planificado F11 |
| S-021 | Logs de auditoría del API server | 3 | K-037 | `seg-020-auditoria` | C L | [doc](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/) | CKS-RUN-5 | Pendiente: planificado F11 |
| S-022 | Inmutabilidad en ejecución (readOnlyRootFilesystem) | 3 | K-025 | `seg-021-inmutabilidad` | E C L | [doc](https://kubernetes.io/docs/tasks/configure-pod-container/security-context/) | CKS-RUN-4 | Pendiente: planificado F11 |
| S-025 | Versiones soportadas y parches de seguridad de Kubernetes — Parcial: política e inspección; la actualización práctica depende de K-042 | 3 | K-001 | `seg-023-versiones` | E C L | [doc](https://kubernetes.io/releases/) | CKS-HAR-4 | Pendiente: planificado F11 |
| S-017 | AppArmor — Requiere host con AppArmor (p. ej. Ubuntu). Codespaces y WSL2: sin verificar | 4 | S-016 | `seg-016-apparmor` | L | [doc](https://kubernetes.io/docs/tutorials/security/apparmor/) | CKS-SYS-4 | Pendiente: planificado F11 |
| S-018 | Multi-tenancy: namespaces, cuotas, RBAC y NetworkPolicies | 4 | K-035, K-021 | `seg-017-multitenancy` | C L | [doc](https://kubernetes.io/docs/concepts/security/multi-tenancy/) | CKS-MIC-3 | Pendiente: planificado F11 |
| S-019 | Contenedores sandbox con RuntimeClass (gVisor) — runsc dentro de nodos kind: sin verificar | 4 | S-018 | — | — | [doc](https://kubernetes.io/docs/concepts/containers/runtime-class/) | CKS-MIC-3 | **Pendiente**: sin laboratorio viable |
| S-020 | Cifrado Pod a Pod (Cilium o Istio) — Cilium en kind es posible pero reemplaza el CNI y consume bastante RAM; medir contra 8 GB en F11 | 4 | K-021 | — | — | [doc](https://docs.cilium.io/) | CKS-MIC-4 | **Pendiente**: sin laboratorio viable |
| S-023 | Detección en tiempo de ejecución con Falco — Requiere driver eBPF moderno en el kernel del host; viabilidad en Codespaces, WSL2 y macOS sin verificar | 4 | S-021 | — | — | [doc](https://falco.org/docs/) | CKS-RUN-1, CKS-RUN-2 | **Pendiente**: sin laboratorio viable |
| S-024 | Investigación: fases de ataque en auditoría y eventos | 4 | S-021 | `seg-022-forense` | C L | [doc](https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/) | CKS-RUN-3, CKS-RUN-2 | Pendiente: planificado F11 |

### Proyectos integradores (jefes)

| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |
|---|---|---|---|---|---|---|---|---|
| X-001 | Jefe N0 «Tu primer día»: terminal, Git y YAML | 0 | P-005, P-030, P-040 | `jefe-0-primer-dia` | E C L | [doc](https://git-scm.com/book/es/v2) | — | Pendiente: planificado F2 |
| X-002 | Jefe N1: contenerizar y desplegar una app (Dockerfile → kind → Service) | 1 | D-009, K-008 | `jefe-1-primer-despliegue` | E C L | [doc](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/) | — | Pendiente: planificado F4 |
| X-003 | Jefe N2: incidente en producción (sondas, recursos, NetworkPolicy y ConfigMap rotos) | 2 | K-033, K-021, K-012 | `jefe-2-incidente` | E C L | [doc](https://kubernetes.io/docs/tasks/debug/) | CKA-TS-5 | Pendiente: planificado F4 |
| X-004 | Jefe N3: plataforma GitOps (OpenTofu + chart propio + Flux) | 3 | T-013, H-003, G-007 | `jefe-3-plataforma-gitops` | C L | [doc](https://fluxcd.io/flux/concepts/) | — | Pendiente: planificado F8 |
| X-005 | Jefe N3 admin: plano de control caído (pod estático, kubelet, etcd) | 3 | K-037, K-038, K-039 | `jefe-3-plano-control` | C L | [doc](https://kubernetes.io/docs/tasks/debug/debug-cluster/) | CKA-TS-1, CKA-TS-2 | Pendiente: planificado F10 |
| X-006 | Jefe N4: cadena segura de extremo a extremo (build, SBOM, firma, admisión, auditoría, alertas) | 4 | S-004, S-005, S-021, O-004 | `jefe-4-cadena-segura` | C L | [doc](https://kubernetes.io/docs/concepts/security/) | — | Pendiente: planificado F12 |
| X-007 | Jefe N4: aprovisionar con OpenTofu y configurar con Ansible una flota de contenedores | 4 | T-013, A-009 | `jefe-4-flota` | C L | [doc](https://opentofu.org/docs/intro/) | — | Pendiente: planificado F12 |

## Conceptos sin laboratorio viable (decisiones abiertas)

- **K-041** Preparar infraestructura e instalar un clúster con kubeadm desde cero: kind usa kubeadm por dentro, pero no deja practicar init/join desde cero. Opción a evaluar: VMs locales (Lima o Multipass); con 8 GB queda justo
- **K-042** Actualizar un clúster con kubeadm: Mismo bloqueo que K-041; kind no actualiza en caliente
- **T-022** Secretos con Vault u OpenBao: Vault es BSL. Evaluar OpenBao (MPL-2.0) en contenedor y su compatibilidad con el proveedor de Vault; sin verificar
- **T-024** HCP Terraform: ejecuciones, colaboración, workspaces, proyectos e integraciones: Requiere cuenta HCP (decisión D5). Solo teoría y cuestionario
- **A-016** Pruebas de roles con Molecule: Evaluar Molecule con driver de contenedores en F7
- **G-010** Despliegue progresivo automatizado (canary): Evaluar Flagger o Argo Rollouts en F8
- **S-019** Contenedores sandbox con RuntimeClass (gVisor): runsc dentro de nodos kind: sin verificar
- **S-020** Cifrado Pod a Pod (Cilium o Istio): Cilium en kind es posible pero reemplaza el CNI y consume bastante RAM; medir contra 8 GB en F11
- **S-023** Detección en tiempo de ejecución con Falco: Requiere driver eBPF moderno en el kernel del host; viabilidad en Codespaces, WSL2 y macOS sin verificar

## Avisos del validador

- T-017: emulado en nivel 3 (permitido como selección, decisión D3)
- T-023: emulado en nivel 3 (permitido como selección, decisión D3)
- G-006: emulado en nivel 3 (permitido como selección, decisión D3)
- O-008: emulado en nivel 3 (permitido como selección, decisión D3)
- S-007: emulado en nivel 3 (permitido como selección, decisión D3)
- S-013: emulado en nivel 3 (permitido como selección, decisión D3)
- S-022: emulado en nivel 3 (permitido como selección, decisión D3)
- S-025: emulado en nivel 3 (permitido como selección, decisión D3)
