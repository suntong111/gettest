#!/usr/bin/env bash
set -euo pipefail

# 为 mirrored networking 选择相机网段对应的本机地址，避免内核误用其他网段的首个地址。
camera_subnet="${CAMERA_SUBNET:-192.168.100.0/24}"
camera_prefix="${CAMERA_PREFIX:-192.168.100.}"
camera_interface="${CAMERA_INTERFACE:-eth0}"
source_ip=""

while read -r address; do
  case "$address" in
    "${camera_prefix}"*)
      source_ip="${address%/*}"
      break
      ;;
  esac
done < <(/usr/sbin/ip -o -4 address show dev "$camera_interface" | /usr/bin/awk '{print $4}')

if [[ -z "$source_ip" ]]; then
  echo "camera source address not found on ${camera_interface} for prefix ${camera_prefix}" >&2
  exit 1
fi

/usr/sbin/ip route replace "$camera_subnet" dev "$camera_interface" src "$source_ip" metric 281
echo "camera route ready: subnet=${camera_subnet} interface=${camera_interface} source=${source_ip}"
