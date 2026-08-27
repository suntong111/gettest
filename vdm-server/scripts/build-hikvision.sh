#!/usr/bin/env bash
set -euo pipefail

# 使用用户提供的完整海康 SDK 构建 Linux CGO 版本，禁止混用不同版本动态库。
SOURCE="${HIKVISION_SDK_SOURCE:-}"
if [[ -z "$SOURCE" ]]; then
  echo "HIKVISION_SDK_SOURCE is required" >&2
  exit 1
fi

if [[ -f "$SOURCE/libhcnetsdk.so" ]]; then
  LIB_DIR="$SOURCE"
elif [[ -f "$SOURCE/库文件/libhcnetsdk.so" ]]; then
  LIB_DIR="$SOURCE/库文件"
else
  echo "libhcnetsdk.so not found below HIKVISION_SDK_SOURCE" >&2
  exit 1
fi

PROJECT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$PROJECT_DIR"
LD_LIBRARY_PATH="$LIB_DIR:$LIB_DIR/HCNetSDKCom${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}" \
  CGO_ENABLED=1 CGO_LDFLAGS="-L$LIB_DIR" go test -tags hikvision ./...
CGO_ENABLED=1 CGO_LDFLAGS="-L$LIB_DIR" go build -tags hikvision -o bin/vdm-server-linux-amd64 ./cmd/vdm
echo "built $PROJECT_DIR/bin/vdm-server-linux-amd64"
