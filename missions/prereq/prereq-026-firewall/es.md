## Caso real

Un servidor recién creado escucha en más puertos de los que crees. La práctica estándar es denegar todo lo que entra y abrir solo lo necesario. En Linux moderno eso se hace con **nftables** (el sucesor de iptables), que también usan Docker y kube-proxy por debajo.

## Concepto

nftables organiza las reglas en **tablas** (con una familia: `ip`, `ip6`, `inet` para ambas) que contienen **cadenas**. Una **cadena base** se engancha a un punto del camino de los paquetes:

| Gancho | Paquetes |
|---|---|
| `input` | dirigidos a esta máquina |
| `forward` | que la atraviesan (enrutamiento, contenedores) |
| `output` | generados por esta máquina |

Cada cadena tiene una **política** por defecto (`accept` o `drop`) y reglas que se evalúan en orden:

```
table inet filtro {
    chain entrada {
        type filter hook input priority filter; policy drop;
        ct state established,related accept   # respuestas a conexiones que abrimos nosotros
        iif "lo" accept                       # localhost
        tcp dport 22 accept                   # SSH
    }
}
```

| Orden | Qué hace |
|---|---|
| `sudo nft list ruleset` | muestra todas las reglas |
| `sudo nft -f archivo` | carga reglas desde un archivo |
| `sudo nft add rule inet filtro entrada tcp dport 80 accept` | añade una regla |
| `sudo nft flush ruleset` | borra todo |

Como en la misión anterior, el taller tiene `NET_ADMIN`: estas reglas afectan solo a la red del taller, no a tu máquina. **Cuidado en un servidor remoto**: con `policy drop` y sin abrir SSH, te quedas fuera.

## Reto

Crea la tabla `inet filtro` con una cadena `entrada` enganchada a `input` con política `drop` que permita solo: conexiones establecidas o relacionadas, la interfaz `lo` y el puerto TCP 22.

## Solución explicada

```
cat > ~/cortafuegos.nft <<'EOF'
table inet filtro {
    chain entrada {
        type filter hook input priority filter; policy drop;
        ct state established,related accept
        iif "lo" accept
        tcp dport 22 accept
    }
}
EOF
sudo nft -f ~/cortafuegos.nft
sudo nft list ruleset
```

En un servidor, este archivo iría en `/etc/nftables.conf` con el servicio `nftables` habilitado para que se cargue al arrancar.

## Errores comunes

- **Política drop sin `ct state established,related accept`**: cortas las respuestas a tus propias conexiones (DNS, apt, curl).
- **Sin `iif "lo" accept`**: rompes servicios que hablan por localhost.
- **Orden de las reglas**: una regla `drop` antes de un `accept` gana.
- **Mezclar iptables y nftables** sin saberlo: pueden coexistir reglas de ambos y confundirte.
