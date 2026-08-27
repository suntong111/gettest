#!/usr/bin/env bash
set -euo pipefail

# 本脚本只安装复现版，不覆盖 /cloud/biliver/nmm_server 和 NMM-Manager.service。
SOURCE_DIR="$(cd "$(dirname "$0")/.." && pwd)"
INSTALL_DIR="/opt/webmims/nmm-server-reproduced"
SERVICE_FILE="/etc/systemd/system/webmims-nmm-reproduced.service"

test "${INSTALL_DIR}" = "/opt/webmims/nmm-server-reproduced"
install -d -m 0755 "${INSTALL_DIR}/bin" "${INSTALL_DIR}/config" "${INSTALL_DIR}/data" "${INSTALL_DIR}/logs"
install -m 0755 "${SOURCE_DIR}/bin/nmm-server-linux-amd64" "${INSTALL_DIR}/bin/nmm-server"
install -m 0644 "${SOURCE_DIR}/config/server.json" "${INSTALL_DIR}/config/server.json"
install -m 0644 "${SOURCE_DIR}/deploy/nmm-reproduced.service" "${SERVICE_FILE}"
systemctl daemon-reload
systemctl enable --now webmims-nmm-reproduced.service
systemctl --no-pager --full status webmims-nmm-reproduced.service
