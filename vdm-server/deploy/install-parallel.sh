#!/usr/bin/env bash
set -euo pipefail

# Installs beside the original /cloud/biliver/vdm_server and never overwrites it.
SOURCE_DIR="$(cd "$(dirname "$0")/.." && pwd)"
INSTALL_DIR="/opt/webmims/vdm-server-reproduced"
SERVICE_FILE="/etc/systemd/system/webmims-vdm-reproduced.service"
SERVICE_OVERRIDE_DIR="/etc/systemd/system/webmims-vdm-reproduced.service.d"
SDK_SOURCE="${HIKVISION_SDK_SOURCE:-}"

if [[ -z "$SDK_SOURCE" ]]; then
  echo "HIKVISION_SDK_SOURCE is required; use the same SDK directory used by scripts/build-hikvision.sh" >&2
  exit 1
fi
if [[ -f "$SDK_SOURCE/libhcnetsdk.so" ]]; then
  SDK_LIB_DIR="$SDK_SOURCE"
elif [[ -f "$SDK_SOURCE/库文件/libhcnetsdk.so" ]]; then
  SDK_LIB_DIR="$SDK_SOURCE/库文件"
else
  echo "libhcnetsdk.so not found below HIKVISION_SDK_SOURCE" >&2
  exit 1
fi

install -d -m 0755 \
  "$INSTALL_DIR/bin" \
  "$INSTALL_DIR/config" \
  "$INSTALL_DIR/data/voice" \
	"$INSTALL_DIR/lib/hikvision" \
  "$INSTALL_DIR/scripts" \
  "$SERVICE_OVERRIDE_DIR" \
  "$INSTALL_DIR/logs"
install -m 0755 "$SOURCE_DIR/bin/vdm-server-linux-amd64" "$INSTALL_DIR/bin/vdm-server"
install -m 0644 "$SOURCE_DIR/config/server.json" "$INSTALL_DIR/config/server.json"
cp -a "$SDK_LIB_DIR/." "$INSTALL_DIR/lib/hikvision/"
install -m 0644 "$SOURCE_DIR/deploy/webmims-vdm-reproduced.service" "$SERVICE_FILE"
install -m 0755 "$SOURCE_DIR/deploy/repair-mirrored-routes.sh" "$INSTALL_DIR/scripts/repair-mirrored-routes.sh"
install -m 0644 "$SOURCE_DIR/deploy/webmims-vdm-reproduced-mirrored-routes.conf" \
  "$SERVICE_OVERRIDE_DIR/10-mirrored-routes.conf"
systemctl daemon-reload
systemctl enable webmims-vdm-reproduced.service
systemctl restart webmims-vdm-reproduced.service
systemctl --no-pager --full status webmims-vdm-reproduced.service
