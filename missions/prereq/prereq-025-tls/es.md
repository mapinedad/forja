## Caso real

Toca servir una API por HTTPS en un entorno de pruebas, configurar un Ingress con TLS o depurar el clásico «certificate is not valid for this name». Todo pasa por entender qué contiene un certificado y cómo se genera.

## Concepto

**TLS** cifra la conexión y demuestra la identidad del servidor con un **certificado X.509**, que contiene:

- el **sujeto** (`CN=...`) y los **nombres alternativos** (SAN): para qué nombres vale. Los navegadores solo miran el SAN;
- la **clave pública**, cuya pareja privada guarda el servidor (nunca se comparte);
- el **emisor** (la autoridad que lo firma) y las fechas de **validez**.

Un certificado **autofirmado** lo firma su propia clave: sirve para pruebas, pero los clientes no confían en él salvo que lo añadas a mano. En producción lo firma una autoridad (Let's Encrypt, la CA interna de tu empresa; Kubernetes tiene la suya).

| Orden | Qué hace |
|---|---|
| `openssl req -x509 -newkey rsa:2048 -nodes -keyout k.key -out c.crt -days 30 -subj "/CN=nombre" -addext "subjectAltName=DNS:nombre"` | clave + certificado autofirmado |
| `openssl x509 -in c.crt -noout -text` | todo el contenido |
| `openssl x509 -in c.crt -noout -subject -dates -ext subjectAltName` | lo esencial |
| `openssl s_client -connect host:443 -servername host` | el certificado de un servidor real |

## Reto

En `~/tls`:

1. Genera una clave privada `forja.key` y un certificado autofirmado `forja.crt` con `CN=forja.test`, válido **30 días**, con SAN `forja.test` y `www.forja.test`.
2. Deja la clave privada con permisos `600`.

## Solución explicada

```
mkdir -p ~/tls && cd ~/tls
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout forja.key -out forja.crt -days 30 \
  -subj "/CN=forja.test" \
  -addext "subjectAltName=DNS:forja.test,DNS:www.forja.test"
chmod 600 forja.key
openssl x509 -in forja.crt -noout -subject -dates -ext subjectAltName
```

`-nodes` («no DES») guarda la clave sin contraseña, lo habitual para un servidor que arranca solo. Por eso es vital protegerla con permisos.

## Errores comunes

- **Sin SAN**: el certificado vale solo para el CN y los navegadores y clientes modernos lo rechazan.
- **Clave legible por otros** (644): cualquiera con acceso a la máquina podría suplantar al servidor.
- **Clave y certificado de generaciones distintas**: el servidor falla con «key values mismatch».
- **Confiar en un autofirmado en producción**: los clientes tendrían que desactivar la verificación, que es justo lo que TLS pretende evitar.
