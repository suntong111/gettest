#!/usr/bin/env bash
set -Eeuo pipefail

HTTP_PORT="${ZLM_HTTP_PORT:-18080}"
RTSP_PORT="${ZLM_RTSP_PORT:-8554}"
RTMP_PORT="${ZLM_RTMP_PORT:-11935}"
CONFIG_FILE="${ZLM_CONFIG_FILE:-/etc/webmims/live-server1/config.ini}"
MANAGE_PORT="${LIVE_SERVER1_MANAGE_PORT:-19003}"
FLV_PORT="${LIVE_SERVER1_FLV_PORT:-19001}"
HLS_PORT="${LIVE_SERVER1_HLS_PORT:-19002}"

api_secret="$(awk -F= '/^\[api\]$/{active=1;next} /^\[/{active=0} active && /^secret=/{print substr($0,8);exit}' "${CONFIG_FILE}")"
if [[ -z "${api_secret}" ]]; then
  echo "无法从 ${CONFIG_FILE} 读取 API secret" >&2
  exit 1
fi

echo "检查 systemd 服务"
systemctl is-active --quiet webmims-live-server1.service
systemctl is-active --quiet webmims-live-server1-zlm.service

echo "检查监听端口"
for port in "${HTTP_PORT}" "${RTSP_PORT}" "${RTMP_PORT}" "${MANAGE_PORT}" "${FLV_PORT}" "${HLS_PORT}"; do
  if ! ss -lnt | awk '{print $4}' | grep -Eq ":${port}$"; then
    echo "端口 ${port} 未监听" >&2
    exit 1
  fi
done

echo "检查 ZLM API"
response="$(curl --noproxy '*' -fsS --get "http://127.0.0.1:${HTTP_PORT}/index/api/getServerConfig" --data-urlencode "secret=${api_secret}")"
if ! grep -q '"code"[[:space:]]*:[[:space:]]*0' <<<"${response}"; then
  echo "ZLM API 返回异常：${response}" >&2
  exit 1
fi

echo "检查媒体列表 API"
response="$(curl --noproxy '*' -fsS --get "http://127.0.0.1:${HTTP_PORT}/index/api/getMediaList" --data-urlencode "secret=${api_secret}")"
if ! grep -q '"code"[[:space:]]*:[[:space:]]*0' <<<"${response}"; then
  echo "媒体列表 API 返回异常：${response}" >&2
  exit 1
fi

echo "检查原版状态兼容接口"
response="$(curl --noproxy '*' -fsS "http://127.0.0.1:${MANAGE_PORT}/stat/livestat")"
if ! grep -q '"publishers"' <<<"${response}" || ! grep -q '"players"' <<<"${response}"; then
  echo "兼容状态接口返回异常：${response}" >&2
  exit 1
fi

echo "live-server1 基础检查通过：HTTP/API=${HTTP_PORT} RTSP=${RTSP_PORT} RTMP=${RTMP_PORT} Manage=${MANAGE_PORT}"
