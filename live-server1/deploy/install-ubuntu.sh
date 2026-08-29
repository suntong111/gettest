#!/usr/bin/env bash
set -Eeuo pipefail

# install-ubuntu.sh 在 Ubuntu 24.04 中安装一个完全独立的 ZLMediaKit 实例。
# 它不停止、不覆盖现有 live-server、VMS、VDM、Gin 或 Nginx。

if [[ "${EUID}" -ne 0 ]]; then
  echo "请使用 root 执行：sudo bash deploy/install-ubuntu.sh" >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

# shellcheck disable=SC1091
source "${PROJECT_DIR}/VERSION"
# shellcheck disable=SC1091
source "${PROJECT_DIR}/config/runtime.env"

INSTALL_ROOT="/opt/webmims/live-server1"
SOURCE_DIR="${INSTALL_ROOT}/src/ZLMediaKit"
BUILD_DIR="${SOURCE_DIR}/build"
BIN_DIR="${INSTALL_ROOT}/bin"
CONFIG_DIR="/etc/webmims/live-server1"
CONFIG_FILE="${CONFIG_DIR}/config.ini"
DATA_DIR="/var/lib/webmims/live-server1"
WWW_DIR="${DATA_DIR}/www"
SERVICE_USER="webmims-zlm"
SERVICE_FILE="/etc/systemd/system/webmims-live-server1.service"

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
    echo "配置项不存在：[${section}] ${key}" >&2
    exit 1
  fi
  mv -- "${temporary}" "${file}"
}

echo "[1/7] 安装 ZLMediaKit 官方构建依赖"
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends \
  build-essential \
  ca-certificates \
  cmake \
  curl \
  git \
  libssl-dev

if ! id "${SERVICE_USER}" >/dev/null 2>&1; then
  useradd --system --home-dir "${DATA_DIR}" --shell /usr/sbin/nologin "${SERVICE_USER}"
fi

install -d -m 0755 "${INSTALL_ROOT}/src" "${BIN_DIR}" "${CONFIG_DIR}"
install -d -o "${SERVICE_USER}" -g "${SERVICE_USER}" -m 0750 "${DATA_DIR}" "${WWW_DIR}"

echo "[2/7] 获取并锁定 ZLMediaKit 提交 ${ZLM_COMMIT}"
if [[ ! -d "${SOURCE_DIR}/.git" ]]; then
  git clone https://github.com/ZLMediaKit/ZLMediaKit.git "${SOURCE_DIR}"
fi
git -C "${SOURCE_DIR}" fetch --depth 1 origin "${ZLM_COMMIT}"
git -C "${SOURCE_DIR}" checkout --detach "${ZLM_COMMIT}"
git -C "${SOURCE_DIR}" submodule sync --recursive
# 该锁定提交默认把子模块指向 Gitee。现场 WSL 到 Gitee TLS 不稳定，
# 使用各项目对应的 GitHub 仓库；只改变下载入口，不改变主仓库锁定的子模块提交。
git -C "${SOURCE_DIR}" config submodule.ZLToolKit.url https://github.com/ZLMediaKit/ZLToolKit.git
git -C "${SOURCE_DIR}" config submodule.3rdpart/media-server.url https://github.com/ireader/media-server.git
git -C "${SOURCE_DIR}" config submodule.3rdpart/jsoncpp.url https://github.com/open-source-parsers/jsoncpp.git
git -C "${SOURCE_DIR}" config submodule.www/webassist.url https://github.com/victor1002/zlm_webassist.git
git -C "${SOURCE_DIR}" config submodule.3rdpart/pybind11.url https://github.com/pybind/pybind11.git
# 如果前一次下载中断，子模块自己的 origin 可能仍保留 Gitee，显式改正后再更新。
for mapping in \
  "3rdpart/ZLToolKit|https://github.com/ZLMediaKit/ZLToolKit.git" \
  "3rdpart/jsoncpp|https://github.com/open-source-parsers/jsoncpp.git" \
  "3rdpart/media-server|https://github.com/ireader/media-server.git"; do
  module_path="${mapping%%|*}"
  module_url="${mapping#*|}"
  if git -C "${SOURCE_DIR}/${module_path}" rev-parse --git-dir >/dev/null 2>&1; then
    git -C "${SOURCE_DIR}/${module_path}" remote set-url origin "${module_url}"
  fi
done
# 只拉 MediaServer 编译必需的子模块。www/webassist 是可选管理页面，
# pybind11 只服务于本次关闭的 Python/C API，均不进入生产运行链路。
git -C "${SOURCE_DIR}" submodule update --init --depth 1 \
  3rdpart/ZLToolKit \
  3rdpart/jsoncpp \
  3rdpart/media-server
# 中断过的浅克隆可能只有 Git 元数据而没有工作树。按照主仓库 gitlink 的
# 精确提交重新检出，避免把子模块 master 误当成锁定版本。
for module_path in 3rdpart/ZLToolKit 3rdpart/jsoncpp 3rdpart/media-server; do
  expected_commit="$(git -C "${SOURCE_DIR}" rev-parse "HEAD:${module_path}")"
  git -C "${SOURCE_DIR}/${module_path}" fetch --depth 1 origin "${expected_commit}"
  git -C "${SOURCE_DIR}/${module_path}" checkout --force --detach "${expected_commit}"
done

echo "[3/7] 编译原生 RTSP 媒体服务（明确关闭 FFmpeg/WebRTC/测试程序）"
cmake -S "${SOURCE_DIR}" -B "${BUILD_DIR}" \
  -DCMAKE_BUILD_TYPE=Release \
  -DENABLE_FFMPEG=OFF \
  -DENABLE_WEBRTC=OFF \
  -DENABLE_TESTS=OFF \
  -DENABLE_API=OFF
cmake --build "${BUILD_DIR}" --parallel "$(nproc)"

RELEASE_DIR="${SOURCE_DIR}/release/linux/Release"
if [[ ! -x "${RELEASE_DIR}/MediaServer" ]]; then
  echo "没有找到编译产物：${RELEASE_DIR}/MediaServer" >&2
  exit 1
fi

echo "[4/7] 安装二进制、证书和 Web 资源"
install -m 0755 "${RELEASE_DIR}/MediaServer" "${BIN_DIR}/MediaServer"
install -m 0644 "${SOURCE_DIR}/default.pem" "${BIN_DIR}/default.pem"
if [[ -d "${SOURCE_DIR}/www" ]]; then
  cp -a "${SOURCE_DIR}/www/." "${WWW_DIR}/"
fi
chown -R "${SERVICE_USER}:${SERVICE_USER}" "${DATA_DIR}"

echo "[5/7] 生成独立配置和随机 API secret"
if [[ -f "${CONFIG_FILE}" ]]; then
  old_secret="$(awk -F= '/^\[api\]$/{active=1;next} /^\[/{active=0} active && /^secret=/{print substr($0,8);exit}' "${CONFIG_FILE}")"
else
  old_secret=""
fi
install -m 0640 -o root -g "${SERVICE_USER}" "${SOURCE_DIR}/conf/config.ini" "${CONFIG_FILE}"
api_secret="${old_secret:-$(openssl rand -hex 32)}"

set_ini_value api apiDebug 0 "${CONFIG_FILE}"
set_ini_value api secret "${api_secret}" "${CONFIG_FILE}"
set_ini_value api snapRoot "${WWW_DIR}/snap/" "${CONFIG_FILE}"
set_ini_value api defaultSnap "${WWW_DIR}/logo.png" "${CONFIG_FILE}"
set_ini_value api downloadRoot "${WWW_DIR}" "${CONFIG_FILE}"
set_ini_value ffmpeg bin "${INSTALL_ROOT}/disabled/ffmpeg" "${CONFIG_FILE}"
set_ini_value protocol enable_hls 1 "${CONFIG_FILE}"
set_ini_value protocol enable_hls_fmp4 0 "${CONFIG_FILE}"
set_ini_value protocol enable_mp4 0 "${CONFIG_FILE}"
set_ini_value protocol enable_rtsp 1 "${CONFIG_FILE}"
set_ini_value protocol enable_rtmp 1 "${CONFIG_FILE}"
set_ini_value protocol hls_save_path "${WWW_DIR}" "${CONFIG_FILE}"
set_ini_value protocol mp4_save_path "${WWW_DIR}" "${CONFIG_FILE}"
set_ini_value general mediaServerId "${ZLM_MEDIA_SERVER_ID}" "${CONFIG_FILE}"
set_ini_value http port "${ZLM_HTTP_PORT}" "${CONFIG_FILE}"
set_ini_value http rootPath "${WWW_DIR}" "${CONFIG_FILE}"
set_ini_value http sslport 0 "${CONFIG_FILE}"
set_ini_value http dirMenu 0 "${CONFIG_FILE}"
set_ini_value rtmp port "${ZLM_RTMP_PORT}" "${CONFIG_FILE}"
set_ini_value rtp_proxy port "${ZLM_RTP_PROXY_PORT}" "${CONFIG_FILE}"
set_ini_value rtp_proxy port_range "${ZLM_RTP_PORT_RANGE}" "${CONFIG_FILE}"
set_ini_value rtsp port "${ZLM_RTSP_PORT}" "${CONFIG_FILE}"
set_ini_value rtsp sslport 0 "${CONFIG_FILE}"
set_ini_value rtsp rtpTransportType 0 "${CONFIG_FILE}"
set_ini_value rtc signalingPort 0 "${CONFIG_FILE}"
set_ini_value rtc signalingSslPort 0 "${CONFIG_FILE}"
set_ini_value rtc icePort 0 "${CONFIG_FILE}"
set_ini_value rtc iceTcpPort 0 "${CONFIG_FILE}"
set_ini_value rtc port 0 "${CONFIG_FILE}"
set_ini_value rtc tcpPort 0 "${CONFIG_FILE}"
set_ini_value srt port 0 "${CONFIG_FILE}"
set_ini_value onvif port 0 "${CONFIG_FILE}"

echo "[6/7] 安装并启动独立 systemd 服务"
install -m 0644 "${PROJECT_DIR}/deploy/webmims-live-server1.service" "${SERVICE_FILE}"
systemctl daemon-reload
systemctl enable --now webmims-live-server1.service

echo "[7/7] 检查服务和端口"
systemctl --no-pager --full status webmims-live-server1.service
ss -lntup | grep -E ":(${ZLM_RTSP_PORT}|${ZLM_HTTP_PORT}|${ZLM_RTMP_PORT}|${ZLM_RTP_PROXY_PORT})([[:space:]]|$)" || true

echo "安装完成。API secret 保存在 ${CONFIG_FILE} 的 [api] secret，只允许后端读取。"
