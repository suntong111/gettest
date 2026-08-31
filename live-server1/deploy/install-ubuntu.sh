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

if [[ "${ZLM_PUBLIC_HOST}" == "auto" ]]; then
  ZLM_PUBLIC_HOST="$(hostname -I | awk '{print $1}')"
fi
if [[ -z "${ZLM_PUBLIC_HOST}" ]]; then
  echo "无法确定ZLM对外地址，请在config/runtime.env设置ZLM_PUBLIC_HOST" >&2
  exit 1
fi

INSTALL_ROOT="/opt/webmims/live-server1"
SOURCE_DIR="${INSTALL_ROOT}/src/ZLMediaKit"
BUILD_DIR="${SOURCE_DIR}/build"
BIN_DIR="${INSTALL_ROOT}/bin"
CONFIG_DIR="/etc/webmims/live-server1"
CONFIG_FILE="${CONFIG_DIR}/config.ini"
DATA_DIR="/var/lib/webmims/live-server1"
WWW_DIR="${DATA_DIR}/www"
LOG_DIR="${BIN_DIR}/log"
SERVICE_USER="webmims-zlm"
CONTROLLER_SERVICE_FILE="/etc/systemd/system/webmims-live-server1.service"
ZLM_SERVICE_FILE="/etc/systemd/system/webmims-live-server1-zlm.service"
ROUTE_SERVICE_FILE="/etc/systemd/system/webmims-live-server1-route.service"
ROUTE_TIMER_FILE="/etc/systemd/system/webmims-live-server1-route.timer"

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

echo "[1/8] 安装 ZLMediaKit 和兼容控制层构建依赖"
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends \
  build-essential \
  ca-certificates \
  cmake \
  curl \
  git \
  golang-go \
  libssl-dev

if ! id "${SERVICE_USER}" >/dev/null 2>&1; then
  useradd --system --home-dir "${DATA_DIR}" --shell /usr/sbin/nologin "${SERVICE_USER}"
fi

install -d -m 0755 "${INSTALL_ROOT}/src" "${BIN_DIR}" "${CONFIG_DIR}"
install -d -o "${SERVICE_USER}" -g "${SERVICE_USER}" -m 0750 "${DATA_DIR}" "${WWW_DIR}"
# 此锁定版本的 MediaServer 将文件日志固定写到可执行文件旁的 log 目录。
# 目录必须在首次启动前存在且允许专用用户写入，否则 logger 会反复创建文件并
# 最终导致 MediaServer 崩溃。
install -d -o "${SERVICE_USER}" -g "${SERVICE_USER}" -m 0750 "${LOG_DIR}"

echo "[2/8] 获取并锁定 ZLMediaKit 提交 ${ZLM_COMMIT}"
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

echo "[3/8] 编译原生 RTSP 媒体服务（明确关闭 FFmpeg/WebRTC/测试程序）"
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

echo "[4/8] 编译原版接口兼容控制层"
if ! (cd "${PROJECT_DIR}" && GOTOOLCHAIN=local go build -buildvcs=false -trimpath -o "${BUILD_DIR}/live_main" ./cmd/live-main); then
  echo "兼容控制层编译失败；需要 Ubuntu Go 1.22 或更高版本" >&2
  exit 1
fi

echo "[5/8] 安装二进制、证书和 Web 资源"
install -m 0755 "${RELEASE_DIR}/MediaServer" "${BIN_DIR}/MediaServer"
install -m 0755 "${BUILD_DIR}/live_main" "${BIN_DIR}/live_main"
install -m 0755 "${PROJECT_DIR}/scripts/set-public-host.sh" "${BIN_DIR}/set_public_host"
install -m 0755 "${PROJECT_DIR}/scripts/repair-mirrored-routes.sh" "${BIN_DIR}/repair_mirrored_routes"
install -m 0644 "${PROJECT_DIR}/config/route-repair.env" "${CONFIG_DIR}/route-repair.env"
install -m 0644 "${SOURCE_DIR}/default.pem" "${BIN_DIR}/default.pem"
if [[ -d "${SOURCE_DIR}/www" ]]; then
  cp -a "${SOURCE_DIR}/www/." "${WWW_DIR}/"
fi
chown -R "${SERVICE_USER}:${SERVICE_USER}" "${DATA_DIR}"

echo "[6/8] 生成独立配置和随机 API secret"
if [[ -f "${CONFIG_FILE}" ]]; then
  old_secret="$(awk -F= '/^\[api\]$/{active=1;next} /^\[/{active=0} active && /^secret=/{print substr($0,8);exit}' "${CONFIG_FILE}")"
else
  old_secret=""
fi
install -m 0640 -o root -g "${SERVICE_USER}" "${SOURCE_DIR}/conf/config.ini" "${CONFIG_FILE}"
if [[ "${old_secret}" =~ ^[A-Za-z0-9_-]{16,32}$ ]]; then
  api_secret="${old_secret}"
else
  # 当前锁定的 ZLM 版本只接受不超过 32 字符的 API secret。
  api_secret="$(openssl rand -hex 16)"
fi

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

# set_ini_value 通过临时文件原子替换配置；替换完成后必须恢复服务进程的
# 只读组权限，否则 MediaServer 无法读取配置并会悄悄回退到 554 等默认端口。
chown root:"${SERVICE_USER}" "${CONFIG_FILE}"
chmod 0640 "${CONFIG_FILE}"

# REST密钥只由ZLM和兼容控制层读取，不写入项目配置或命令行。
printf '%s\n' "${api_secret}" > "${CONFIG_DIR}/api.secret"
chown root:"${SERVICE_USER}" "${CONFIG_DIR}/api.secret"
chmod 0640 "${CONFIG_DIR}/api.secret"

install -m 0640 -o root -g "${SERVICE_USER}" "${PROJECT_DIR}/config/server.parallel.conf" "${CONFIG_DIR}/server.conf"
cat > "${CONFIG_DIR}/runtime.env" <<EOF
LIVE_SERVER1_ZLM_API_BASE=http://127.0.0.1:${ZLM_HTTP_PORT}
LIVE_SERVER1_ZLM_MEDIA_HTTP_BASE=http://127.0.0.1:${ZLM_HTTP_PORT}
LIVE_SERVER1_ZLM_SECRET_FILE=${CONFIG_DIR}/api.secret
LIVE_SERVER1_RTSP_PUBLIC_BASE=rtsp://${ZLM_PUBLIC_HOST}:${ZLM_RTSP_PORT}
LIVE_SERVER1_RTMP_PUBLIC_BASE=rtmp://${ZLM_PUBLIC_HOST}:${ZLM_RTMP_PORT}
EOF
chown root:"${SERVICE_USER}" "${CONFIG_DIR}/runtime.env"
chmod 0640 "${CONFIG_DIR}/runtime.env"

echo "[7/8] 安装并启动ZLM与兼容控制层systemd服务"
install -m 0644 "${PROJECT_DIR}/deploy/webmims-live-server1-zlm.service" "${ZLM_SERVICE_FILE}"
install -m 0644 "${PROJECT_DIR}/deploy/webmims-live-server1.service" "${CONTROLLER_SERVICE_FILE}"
install -m 0644 "${PROJECT_DIR}/deploy/webmims-live-server1-route.service" "${ROUTE_SERVICE_FILE}"
install -m 0644 "${PROJECT_DIR}/deploy/webmims-live-server1-route.timer" "${ROUTE_TIMER_FILE}"
systemctl daemon-reload
systemctl enable --now webmims-live-server1-route.timer
systemctl enable --now webmims-live-server1-zlm.service
systemctl enable --now webmims-live-server1.service

echo "[8/8] 检查服务和端口"
systemctl --no-pager --full status webmims-live-server1-zlm.service
systemctl --no-pager --full status webmims-live-server1.service
systemctl --no-pager --full status webmims-live-server1-route.timer
ss -lntup | grep -E ":(${ZLM_RTSP_PORT}|${ZLM_HTTP_PORT}|${ZLM_RTMP_PORT}|${ZLM_RTP_PROXY_PORT}|19001|19002|19003|16671)([[:space:]]|$)" || true

echo "安装完成。API secret 保存在 ${CONFIG_FILE} 的 [api] secret，只允许后端读取。"
