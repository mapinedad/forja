## Caso real

«El contenedor tiene IP pero no llega a nada.» Para diagnosticarlo hay que entender cómo se conectan los contenedores: interfaces virtuales, un **puente** que hace de switch, **rutas** y **NAT** para salir a internet. Es lo que Docker monta por ti con `docker0` y lo que un plugin CNI hace en cada nodo de Kubernetes.

## Concepto

- Una **interfaz** es una tarjeta de red, física o virtual (`eth0`, `lo`, `veth...`).
- Un **puente** (*bridge*) es un switch virtual: une varias interfaces en la misma red. `docker0` es el puente de Docker.
- Una **ruta** dice por dónde se llega a una red: `10.98.0.0/24 dev br-forja` o `default via 172.30.0.1`.
- **NAT** (*masquerade*) reescribe la IP de origen para que una red privada salga a internet con la IP de la máquina; Docker la configura con nftables o iptables (lo verás en la misión del cortafuegos).

| Orden | Qué hace |
|---|---|
| `ip -br addr` | interfaces y direcciones, resumido |
| `ip link add br0 type bridge` | crea un puente |
| `ip link set br0 up` | lo levanta |
| `ip addr add 10.0.0.1/24 dev br0` | le asigna una dirección |
| `ip route` | tabla de rutas |
| `ip route add 10.1.0.0/24 dev br0` | ruta estática |

Para esta misión el taller se crea con la capacidad `NET_ADMIN`: puede cambiar **su propia** red (su espacio de nombres de red), no la de tu máquina.

## Reto

1. Crea el puente `br-forja` y levántalo.
2. Asígnale la dirección `10.99.0.1/24`.
3. Añade una ruta a `10.98.0.0/24` a través de `br-forja`.

## Solución explicada

```
sudo ip link add br-forja type bridge
sudo ip link set br-forja up
sudo ip addr add 10.99.0.1/24 dev br-forja
sudo ip route add 10.98.0.0/24 dev br-forja
ip -br addr
ip route
```

Al asignar la dirección, el kernel añade solo la ruta de su red (`10.99.0.0/24 dev br-forja`). La de `10.98.0.0/24` es estática: la añades tú.

## Errores comunes

- **Sin sudo**: «Operation not permitted».
- **Olvidar `up`**: la interfaz existe pero está apagada, y añadir la ruta falla con «Device for nexthop is not up».
- **Máscara olvidada** (`ip addr add 10.99.0.1 dev br-forja`): se asigna como /32.
- **Rutas que desaparecen**: lo hecho con `ip` no sobrevive a un reinicio; en un servidor se configura en netplan, systemd-networkd o NetworkManager.
