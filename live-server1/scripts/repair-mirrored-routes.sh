#!/usr/bin/env bash
# 为 WSL mirrored networking 的每个本机网段设置正确的首选源地址。
# 只依据本机网卡地址生成路由，不读取、枚举或写死摄像机地址。
set -euo pipefail

if ! command -v ip >/dev/null 2>&1; then
  echo "repair-mirrored-routes: ip command is required" >&2
  exit 1
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "repair-mirrored-routes: python3 is required" >&2
  exit 1
fi

route_count=0
while read -r interface cidr; do
  interface="${interface%%@*}"
  source_ip="${cidr%/*}"
  network="$(python3 -c 'import ipaddress,sys; print(ipaddress.ip_interface(sys.argv[1]).network)' "${cidr}")"
  ip route replace "${network}" dev "${interface}" src "${source_ip}" metric 50
  echo "repair-mirrored-routes: network=${network} dev=${interface} src=${source_ip} metric=50"
  route_count=$((route_count + 1))
done < <(ip -o -4 addr show scope global | awk '$2 != "lo" {print $2, $4}')

if [[ "${route_count}" -eq 0 ]]; then
  echo "repair-mirrored-routes: no global IPv4 address found" >&2
  exit 1
fi
