#!/usr/bin/env bash
# 为 WSL mirrored networking 的本机直连网段设置正确的首选源地址。
# 自动模式只依据网卡地址和掩码计算网段，不读取、枚举或写死摄像机地址。
set -euo pipefail

if ! command -v ip >/dev/null 2>&1; then
  echo "repair-mirrored-routes: ip command is required" >&2
  exit 1
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "repair-mirrored-routes: python3 is required" >&2
  exit 1
fi

ROUTE_REPAIR_MODE="${ROUTE_REPAIR_MODE:-auto}"
ROUTE_REPAIR_METRIC="${ROUTE_REPAIR_METRIC:-50}"
ROUTE_REPAIR_ROUTES="${ROUTE_REPAIR_ROUTES:-}"

if [[ "${ROUTE_REPAIR_MODE}" == "disabled" ]]; then
  exit 0
fi
if [[ ! "${ROUTE_REPAIR_METRIC}" =~ ^[0-9]+$ ]]; then
  echo "repair-mirrored-routes: ROUTE_REPAIR_METRIC must be an integer" >&2
  exit 1
fi

declare -A candidates=()
declare -A candidate_count=()

add_candidate() {
  local interface="$1" cidr="$2" source_ip network key
  interface="${interface%%@*}"
  source_ip="${cidr%/*}"
  network="$(python3 -c 'import ipaddress,sys; print(ipaddress.ip_interface(sys.argv[1]).network)' "${cidr}")"
  key="${network}"
  candidates["${key}"]="${network}|${interface}|${source_ip}"
  candidate_count["${key}"]=$(( ${candidate_count["${key}"]:-0} + 1 ))
}

if [[ "${ROUTE_REPAIR_MODE}" == "auto" ]]; then
  while read -r interface cidr; do
    add_candidate "${interface}" "${cidr}"
  done < <(ip -o -4 addr show scope global | awk '$2 != "lo" {print $2, $4}')
elif [[ "${ROUTE_REPAIR_MODE}" == "configured" ]]; then
  if [[ -z "${ROUTE_REPAIR_ROUTES}" ]]; then
    echo "repair-mirrored-routes: configured mode requires ROUTE_REPAIR_ROUTES" >&2
    exit 1
  fi
  IFS=';' read -ra configured_routes <<< "${ROUTE_REPAIR_ROUTES}"
  for entry in "${configured_routes[@]}"; do
    IFS=',' read -r network source_ip interface extra <<< "${entry}"
    if [[ -z "${network}" || -z "${source_ip}" || -z "${interface}" || -n "${extra:-}" ]]; then
      echo "repair-mirrored-routes: invalid configured route '${entry}'" >&2
      exit 1
    fi
    network="$(python3 -c 'import ipaddress,sys; print(ipaddress.ip_network(sys.argv[1], strict=False))' "${network}")"
    if ! python3 -c 'import ipaddress,sys; sys.exit(0 if ipaddress.ip_address(sys.argv[1]) in ipaddress.ip_network(sys.argv[2]) else 1)' "${source_ip}" "${network}"; then
      echo "repair-mirrored-routes: source ${source_ip} is outside ${network}" >&2
      exit 1
    fi
    if ! ip -o -4 addr show dev "${interface}" | awk '{sub(/\/.*/, "", $4); print $4}' | grep -Fxq "${source_ip}"; then
      echo "repair-mirrored-routes: source ${source_ip} is not configured on ${interface}" >&2
      exit 1
    fi
    candidates["${network}"]="${network}|${interface}|${source_ip}"
    candidate_count["${network}"]=1
  done
else
  echo "repair-mirrored-routes: unsupported ROUTE_REPAIR_MODE=${ROUTE_REPAIR_MODE}" >&2
  exit 1
fi

route_count=0
for key in "${!candidates[@]}"; do
  if (( candidate_count["${key}"] != 1 )); then
    echo "repair-mirrored-routes: ambiguous source for ${key}; configure it explicitly" >&2
    continue
  fi
  IFS='|' read -r network interface source_ip <<< "${candidates["${key}"]}"
  current="$(ip -4 route show exact "${network}" 2>/dev/null || true)"
  if [[ " ${current} " != *" dev ${interface} "* || " ${current} " != *" src ${source_ip} "* || " ${current} " != *" metric ${ROUTE_REPAIR_METRIC} "* ]]; then
    ip route replace "${network}" dev "${interface}" src "${source_ip}" metric "${ROUTE_REPAIR_METRIC}"
    echo "repair-mirrored-routes: repaired network=${network} dev=${interface} src=${source_ip} metric=${ROUTE_REPAIR_METRIC}"
  fi
  route_count=$((route_count + 1))
done

if [[ "${route_count}" -eq 0 ]]; then
  echo "repair-mirrored-routes: no unambiguous global IPv4 route found" >&2
  exit 1
fi
