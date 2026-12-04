#!/usr/bin/env bash
# Instala o actualiza eva-api-go como servicio systemd.
# Uso (en el servidor, desde la carpeta donde se copiaron los archivos):
#   sudo ./install.sh
# Necesita en la misma carpeta: eva-api-go (binario), eva-api-go.service y
# .env.example. El .env real solo se crea la primera vez; despues no se toca.
set -euo pipefail

DESTINO=/opt/eva-api-go
USUARIO=eva-api-go
AQUI="$(cd "$(dirname "$0")" && pwd)"

if [[ $EUID -ne 0 ]]; then
  echo "Ejecutar con sudo." >&2
  exit 1
fi

for archivo in eva-api-go eva-api-go.service .env.example; do
  [[ -f "$AQUI/$archivo" ]] || { echo "Falta $archivo en $AQUI" >&2; exit 1; }
done

# Usuario de sistema sin login ni carpeta personal.
id -u "$USUARIO" >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin "$USUARIO"

mkdir -p "$DESTINO"
install -m 0755 -o root -g root "$AQUI/eva-api-go" "$DESTINO/eva-api-go"

if [[ ! -f "$DESTINO/.env" ]]; then
  install -m 0640 -o root -g "$USUARIO" "$AQUI/.env.example" "$DESTINO/.env"
  echo "Se creo $DESTINO/.env desde la plantilla: complete CALLBACK_TARGET_URL y CALLBACK_TOKEN y vuelva a ejecutar."
  echo "  sudo nano $DESTINO/.env"
  exit 0
fi

install -m 0644 -o root -g root "$AQUI/eva-api-go.service" /etc/systemd/system/eva-api-go.service
systemctl daemon-reload
systemctl enable eva-api-go >/dev/null
systemctl restart eva-api-go
sleep 2

systemctl --no-pager --lines=0 status eva-api-go || true
echo
echo "Ultimas lineas del log:"
journalctl -u eva-api-go -n 5 --no-pager
echo
PUERTO="$(grep -E '^PORT=' "$DESTINO/.env" | cut -d= -f2 || true)"
echo "Salud: $(curl -s "http://127.0.0.1:${PUERTO:-8080}/health" || echo 'sin respuesta')"
