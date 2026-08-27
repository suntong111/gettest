#!/usr/bin/env bash
set -euo pipefail

# install-parallel.sh 将复现服务安装到独立目录和端口，不覆盖原 /cloud/biliver/live_server。
SOURCE_DIR="$(cd "$(dirname "$0")/.." && pwd)"
INSTALL_DIR="/opt/webmims/live-server-reproduced"
SERVICE_FILE="/etc/systemd/system/webmims-live-reproduced.service"

sudo install -d -m 0755 "$INSTALL_DIR/bin" "$INSTALL_DIR/config" "$INSTALL_DIR/logs" "$INSTALL_DIR/data/hls"
sudo install -m 0755 "$SOURCE_DIR/bin/live-server-linux-amd64" "$INSTALL_DIR/bin/live-server"
sudo install -m 0644 "$SOURCE_DIR/livego.yaml" "$INSTALL_DIR/livego.yaml"
sudo install -m 0644 "$SOURCE_DIR/deploy/server.parallel.conf" "$INSTALL_DIR/config/server.conf"
sudo install -m 0644 "$SOURCE_DIR/deploy/webmims-live-reproduced.service" "$SERVICE_FILE"
sudo systemctl daemon-reload
sudo systemctl enable --now webmims-live-reproduced.service
sudo systemctl --no-pager --full status webmims-live-reproduced.service
