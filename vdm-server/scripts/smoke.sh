#!/usr/bin/env bash
set -euo pipefail

VDM_HOST="${VDM_HOST:-127.0.0.1}"
VDM_PORT="${VDM_PORT:-16662}"
VDM_MEDIA_PORT="${VDM_MEDIA_PORT:-16663}"
BASE="http://${VDM_HOST}:${VDM_PORT}"
TEST_PCM="$(mktemp /tmp/vdm-smoke-XXXXXX.pcm)"
FILE_ID=""

cleanup() {
  if [[ -n "${FILE_ID}" ]]; then
    curl -fsS -X DELETE "${BASE}/vdm/voicefile?id=${FILE_ID}" >/dev/null || true
  fi
  rm -f "${TEST_PCM}"
}
trap cleanup EXIT

head -c 320 /dev/zero >"${TEST_PCM}"

initial="$(curl -fsS "${BASE}/vdm/voicefile")"
python3 -c 'import json,sys; data=json.loads(sys.argv[1]); assert isinstance(data["voiceFileList"], list)' "${initial}"

upload="$(curl -fsS -F "uploadfile=@${TEST_PCM};filename=vdm-smoke.pcm" "${BASE}/vdm/voicefile")"
FILE_ID="$(python3 -c 'import json,sys; print(json.loads(sys.argv[1])["fileName"])' "${upload}")"
python3 -c 'import json,sys; data=json.loads(sys.argv[1]); assert data["desc"] == "vdm-smoke.pcm" and len(data["fileName"]) == 36' "${upload}"

listed="$(curl -fsS "${BASE}/vdm/voicefile")"
python3 -c 'import json,sys; data=json.loads(sys.argv[1]); target=sys.argv[2]; assert any(item["fileName"] == target for item in data["voiceFileList"])' "${listed}" "${FILE_ID}"

talk_status="$(curl -sS -o /tmp/vdm-smoke-talk.json -w '%{http_code}' -H 'Content-Type: application/json' --data '{"method":"talk","device":[]}' "${BASE}/vdm/playvoice")"
test "${talk_status}" = 400
python3 -c 'import json; data=json.load(open("/tmp/vdm-smoke-talk.json")); assert data["code"] == "svrErrorArgs"'

broadcast_status="$(curl -sS -o /tmp/vdm-smoke-broadcast.json -w '%{http_code}' -H 'Content-Type: application/json' --data '{"method":"broadcast","device":[]}' "${BASE}/vdm/playvoice")"
test "${broadcast_status}" = 400

filecast_status="$(curl -sS -o /tmp/vdm-smoke-filecast.json -w '%{http_code}' -H 'Content-Type: application/json' --data "{\"method\":\"filecast\",\"device\":[],\"fileName\":\"${FILE_ID}\",\"loop\":1}" "${BASE}/vdm/playvoice")"
test "${filecast_status}" = 400

playback_status="$(curl -sS -o /tmp/vdm-smoke-playback.json -w '%{http_code}' -H 'Content-Type: application/json' --data '{}' "${BASE}/vdm/playback")"
test "${playback_status}" = 400
curl -fsS "http://${VDM_HOST}:${VDM_MEDIA_PORT}/healthz" >/dev/null

VDM_HOST="${VDM_HOST}" VDM_PORT="${VDM_PORT}" python3 - <<'PY'
import os
import socket

host = os.environ["VDM_HOST"]
port = int(os.environ["VDM_PORT"])
key = "dmRtLXNtb2tlLWtleS0x"
request = (
    f"GET /ws HTTP/1.1\r\nHost: {host}:{port}\r\n"
    "Connection: Upgrade\r\nUpgrade: websocket\r\n"
    "Sec-WebSocket-Version: 13\r\n"
    f"Sec-WebSocket-Key: {key}\r\nOrigin: http://localhost\r\n\r\n"
).encode()
with socket.create_connection((host, port), timeout=3) as conn:
    conn.sendall(request)
    response = b""
    while b"\r\n\r\n" not in response:
        response += conn.recv(4096)
    # 没有先成功启动硬件会话时必须拒绝 WebSocket，不能再做浏览器 PCM 假回环。
    assert response.startswith(b"HTTP/1.1 409"), response
PY

curl -fsS -X DELETE "${BASE}/vdm/voicefile?id=${FILE_ID}" >/dev/null
FILE_ID=""
rm -f /tmp/vdm-smoke-talk.json /tmp/vdm-smoke-broadcast.json /tmp/vdm-smoke-filecast.json /tmp/vdm-smoke-playback.json
echo "VDM smoke test passed: ${BASE}, media ${VDM_MEDIA_PORT}"
