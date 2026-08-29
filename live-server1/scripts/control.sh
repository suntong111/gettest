#!/usr/bin/env bash
set -Eeuo pipefail

command_name="${1:-status}"
service_name="webmims-live-server1.service"

case "${command_name}" in
  start|stop|restart)
    sudo systemctl "${command_name}" "${service_name}"
    sudo systemctl --no-pager --full status "${service_name}"
    ;;
  status)
    systemctl --no-pager --full status "${service_name}"
    ;;
  logs)
    journalctl -u "${service_name}" -n 200 --no-pager
    ;;
  follow)
    journalctl -u "${service_name}" -f
    ;;
  *)
    echo "用法：$0 {start|stop|restart|status|logs|follow}" >&2
    exit 2
    ;;
esac

