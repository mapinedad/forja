# Taller de Forja: la máquina Linux de las misiones de prerrequisitos (modos Codespaces y local).
# Forja la construye en tu máquina la primera vez (`forja start`); no se descarga ninguna imagen
# propia de Forja. Base fijada por digest (resuelto en GitHub Actions el 2026-12-27); los paquetes
# siguen las actualizaciones de seguridad de Debian 13 «trixie» (https://packages.debian.org/trixie/).
FROM debian:trixie-slim@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979

ENV LANG=C.UTF-8
ARG DEBIAN_FRONTEND=noninteractive

# Herramientas de los laboratorios. `tree` NO se instala: lo instala el jugador en la misión de apt.
# systemd se instala por systemctl y systemd-analyze (no arranca: el proceso 1 es docker-init).
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      bash bind9-dnsutils ca-certificates curl git iproute2 jq less nano netcat-openbsd \
      nftables openssl procps sudo systemd \
 && rm -rf /var/lib/apt/lists/*

# Rama inicial de git: main (igual que el emulador). Sin esto, git init crea «master».
RUN git config --system init.defaultBranch main

# Usuario del jugador: uid 1000, grupo sudo y sudo sin contraseña (es un entorno desechable).
RUN useradd --create-home --uid 1000 --shell /bin/bash forja \
 && usermod --append --groups sudo forja \
 && printf 'forja ALL=(ALL) NOPASSWD:ALL\n' > /etc/sudoers.d/forja \
 && chmod 0440 /etc/sudoers.d/forja

# Perfil igual al del emulador (internal/emu/shell/sistema.go): ~/.profile lee ~/.bashrc y añade
# ~/bin y ~/.local/bin al PATH si existen.
RUN printf '%s\n' \
      '# ~/.profile: lo lee el shell de login (el de /etc/skel de Debian, simplificado).' \
      'if [ -n "$BASH_VERSION" ] && [ -f "$HOME/.bashrc" ]; then' \
      '    . "$HOME/.bashrc"' \
      'fi' \
      'if [ -d "$HOME/bin" ] ; then' \
      '    PATH="$HOME/bin:$PATH"' \
      'fi' \
      'if [ -d "$HOME/.local/bin" ] ; then' \
      '    PATH="$HOME/.local/bin:$PATH"' \
      'fi' > /home/forja/.profile \
 && printf '# ~/.bashrc del taller de Forja\n' > /home/forja/.bashrc \
 && rm -f /home/forja/.bash_logout \
 && chown forja:forja /home/forja/.profile /home/forja/.bashrc \
 && chmod 0750 /home/forja

WORKDIR /home/forja
CMD ["sleep", "infinity"]
