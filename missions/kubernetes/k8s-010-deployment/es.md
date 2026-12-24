## Caso real

Tu contenedor de nginx funciona, pero corre en **una sola** máquina y, si el proceso muere, nadie lo vuelve a levantar. En producción quieres varias copias y que el sistema reemplace solo las que fallen. Para eso existe Kubernetes.

## Concepto

En Kubernetes no ejecutas contenedores a mano: **declaras el estado que quieres** y los controladores trabajan para alcanzarlo.

- Un **Pod** es la unidad mínima: uno o más contenedores que se ejecutan juntos.
- Un **ReplicaSet** mantiene un número fijo de Pods idénticos.
- Un **Deployment** gestiona ReplicaSets y añade actualizaciones progresivas y rollback. Es lo que usarás casi siempre.

Si le pides 3 réplicas y borras un Pod, el ReplicaSet crea otro: el Deployment "se cura solo". Los Pods de un Deployment llevan una etiqueta (`app=web`) y el Deployment los encuentra con un **selector** sobre esa etiqueta.

Comandos útiles:

- `kubectl get deployments,replicasets,pods -n NAMESPACE`
- `kubectl describe deployment NOMBRE -n NAMESPACE`
- `kubectl rollout status deployment/NOMBRE -n NAMESPACE` espera a que el despliegue termine.

## Reto

En el namespace `forja-k8s-010` (el juego lo crea al iniciar la misión), crea un Deployment que cumpla:

1. Se llama `web`.
2. Usa la imagen `nginx:1.30-alpine`.
3. Pide **3 réplicas** y las 3 están **listas**.
4. Sus Pods llevan la etiqueta `app=web` y el selector la usa.

En modo real, antes de empezar ejecuta `eval "$(forja env)"` para que `kubectl` apunte al clúster del juego y no a los tuyos.

## Solución explicada

```
kubectl create deployment web --image=nginx:1.30-alpine --replicas=3 -n forja-k8s-010
kubectl rollout status deployment/web -n forja-k8s-010
```

- `kubectl create deployment web` crea el Deployment y, como efecto, pone la etiqueta `app=web` en la plantilla de Pods y la usa en el selector.
- `--replicas=3` fija `spec.replicas`, que es el estado **deseado**.
- `-n forja-k8s-010` evita crearlo en el namespace `default` por accidente.
- `rollout status` espera a que `status.readyReplicas` llegue a 3: ese es el estado **real**, el que valida el juego.

Prueba la autorreparación: `kubectl delete pod -n forja-k8s-010 -l app=web --wait=false` y vuelve a listar los Pods; aparecerán Pods nuevos. Con el mismo resultado podrías haber escrito un manifiesto YAML y aplicarlo con `kubectl apply -f`: el juego valida el estado, no el camino.

## Errores comunes

- **Olvidar `-n forja-k8s-010`**: el Deployment queda en `default` y la validación no lo encuentra.
- **Validar demasiado pronto**: `spec.replicas` ya es 3, pero `status.readyReplicas` tarda unos segundos en llegar. Usa `kubectl rollout status`.
- **Corregir creando otro Deployment**: si te equivocaste de réplicas, no hace falta borrar; `kubectl scale deployment web --replicas=3 -n forja-k8s-010` ajusta el estado deseado.
- **Apuntar al clúster equivocado** (modo real): si no ejecutaste `eval "$(forja env)"`, `kubectl` usa tu contexto habitual.
