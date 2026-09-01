#!/usr/bin/env bash
set -Eeuo pipefail

config_file=/opt/zlm/config/config.ini
secret_file=/opt/zlm/config/api.secret

set_ini_value() {
  local section="$1"
  local key="$2"
  local value="$3"
  local file="$4"
  local temporary
  temporary="$(mktemp)"
  if ! awk -v section="${section}" -v key="${key}" -v value="${value}" '
    BEGIN { active = 0; replaced = 0 }
    $0 == "[" section "]" { active = 1; print; next }
    /^\[/ { active = 0 }
    active && index($0, key "=") == 1 { print key "=" value; replaced = 1; next }
    { print }
    END { if (!replaced) exit 42 }
  ' "${file}" > "${temporary}"; then
    rm -f -- "${temporary}"
    echo "missing ZLMediaKit setting [${section}] ${key}" >&2
    exit 1
  fi
  mv -- "${temporary}" "${file}"
}

mkdir -p /opt/zlm/config /opt/zlm/log /opt/zlm/www
if [[ ! -s "${config_file}" ]]; then
  cp /opt/zlm/config.ini.default "${config_file}"
fi
# A source checkout created on Windows may carry CRLF line endings. Normalize
# the persisted copy before exact section/key matching with awk.
sed -i 's/\r$//' "${config_file}"
if [[ ! -s "${secret_file}" ]]; then
  openssl rand -hex 16 > "${secret_file}"
fi
api_secret="$(tr -d '\r\n' < "${secret_file}")"
if [[ ! "${api_secret}" =~ ^[A-Za-z0-9_-]{16,32}$ ]]; then
  echo "ZLMediaKit API secret must contain 16-32 URL-safe characters" >&2
  exit 1
fi

set_ini_value api apiDebug 0 "${config_file}"
set_ini_value api secret "${api_secret}" "${config_file}"
set_ini_value api snapRoot /opt/zlm/www/snap/ "${config_file}"
set_ini_value api defaultSnap /opt/zlm/www/logo.png "${config_file}"
set_ini_value api downloadRoot /opt/zlm/www "${config_file}"
set_ini_value ffmpeg bin /opt/zlm/disabled/ffmpeg "${config_file}"
set_ini_value protocol enable_hls 1 "${config_file}"
set_ini_value protocol enable_hls_fmp4 0 "${config_file}"
set_ini_value protocol enable_mp4 0 "${config_file}"
set_ini_value protocol enable_rtsp 1 "${config_file}"
set_ini_value protocol enable_rtmp 1 "${config_file}"
set_ini_value protocol hls_save_path /opt/zlm/www "${config_file}"
set_ini_value protocol mp4_save_path /opt/zlm/www "${config_file}"
set_ini_value general mediaServerId "${ZLM_MEDIA_SERVER_ID:-webmims-zlm-1}" "${config_file}"
set_ini_value http port "${ZLM_HTTP_PORT:-18080}" "${config_file}"
set_ini_value http rootPath /opt/zlm/www "${config_file}"
set_ini_value http sslport 0 "${config_file}"
set_ini_value http dirMenu 0 "${config_file}"
set_ini_value rtmp port "${ZLM_RTMP_PORT:-11935}" "${config_file}"
set_ini_value rtp_proxy port "${ZLM_RTP_PROXY_PORT:-12000}" "${config_file}"
set_ini_value rtp_proxy port_range "${ZLM_RTP_PORT_RANGE:-32000-32999}" "${config_file}"
set_ini_value rtsp port "${ZLM_RTSP_PORT:-8554}" "${config_file}"
set_ini_value rtsp sslport 0 "${config_file}"
set_ini_value rtsp rtpTransportType 0 "${config_file}"
set_ini_value rtc signalingPort 0 "${config_file}"
set_ini_value rtc signalingSslPort 0 "${config_file}"
set_ini_value rtc icePort 0 "${config_file}"
set_ini_value rtc iceTcpPort 0 "${config_file}"
set_ini_value rtc port 0 "${config_file}"
set_ini_value rtc tcpPort 0 "${config_file}"
set_ini_value srt port 0 "${config_file}"
set_ini_value onvif port 0 "${config_file}"

chown -R zlm:zlm /opt/zlm/config /opt/zlm/log /opt/zlm/www
exec gosu zlm:zlm /opt/zlm/MediaServer -s /opt/zlm/default.pem -c "${config_file}" -l 0
