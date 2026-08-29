#!/usr/bin/env bash
set -Eeuo pipefail

if [[ "${EUID}" -ne 0 ]]; then
  echo "set-public-host must run as root" >&2
  exit 1
fi

public_host="${1:-}"
runtime_file="/etc/webmims/live-server1/runtime.env"
service_user="webmims-zlm"

valid_ipv4() {
  local value="$1"
  local octet
  local -a octets
  [[ "${value}" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]] || return 1
  IFS='.' read -r -a octets <<<"${value}"
  for octet in "${octets[@]}"; do
    ((10#${octet} >= 0 && 10#${octet} <= 255)) || return 1
  done
}

if ! valid_ipv4 "${public_host}"; then
  echo "invalid public IPv4 address" >&2
  exit 1
fi
if [[ ! -f "${runtime_file}" ]]; then
  echo "runtime file not found: ${runtime_file}" >&2
  exit 1
fi

rtsp_value="rtsp://${public_host}:8554"
rtmp_value="rtmp://${public_host}:11935"
current_rtsp="$(awk -F= '/^LIVE_SERVER1_RTSP_PUBLIC_BASE=/{print substr($0, index($0, "=") + 1); exit}' "${runtime_file}")"
current_rtmp="$(awk -F= '/^LIVE_SERVER1_RTMP_PUBLIC_BASE=/{print substr($0, index($0, "=") + 1); exit}' "${runtime_file}")"
if [[ "${current_rtsp}" == "${rtsp_value}" && "${current_rtmp}" == "${rtmp_value}" ]]; then
  echo "public media address unchanged: ${public_host}"
  exit 0
fi

temporary="$(mktemp)"
trap 'rm -f -- "${temporary}"' EXIT
awk -v rtsp="${rtsp_value}" -v rtmp="${rtmp_value}" '
  /^LIVE_SERVER1_RTSP_PUBLIC_BASE=/ { print "LIVE_SERVER1_RTSP_PUBLIC_BASE=" rtsp; rtsp_done=1; next }
  /^LIVE_SERVER1_RTMP_PUBLIC_BASE=/ { print "LIVE_SERVER1_RTMP_PUBLIC_BASE=" rtmp; rtmp_done=1; next }
  { print }
  END { if (!rtsp_done || !rtmp_done) exit 42 }
' "${runtime_file}" >"${temporary}"
install -o root -g "${service_user}" -m 0640 "${temporary}" "${runtime_file}"
systemctl restart webmims-live-server1.service
systemctl is-active --quiet webmims-live-server1.service
echo "public media address updated: ${public_host}"
