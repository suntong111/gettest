# VDM Server 独立硬件复现项目

本项目位于独立 `vdm-server`，负责 WebMims 的语音文件、海康语音对讲/广播和历史录像 HTTP-FLV。前端和根 Gin 不承载 `/vdm/playvoice`。

## 已实现能力

- `GET/POST/DELETE /vdm/voicefile`：PCM 文件 CRUD 和持久化元数据。
- `POST /vdm/playvoice`：分别处理 `talk`、`broadcast`、`filecast`。
- `GET /ws`：接收浏览器 8kHz、单声道、16-bit little-endian PCM；设备回调 PCM 原路返回浏览器。
- 海康 HCNetSDK：初始化、登录、音频格式查询、语音启动/停止、G711U/G711A 编解码、设备数据发送、设备音频回调、注销。
- 海康历史录像：按时间启动 SDK 回放、获取真实 PS 数据回调、使用 ffmpeg 直拷 H.264 并把音频转为 AAC、输出 HTTP-FLV。
- 无硬件驱动、空设备、登录失败、通道错误、音频格式不支持和大华未适配均返回真实错误，不再伪造成功或 FLV 数据。

## 构建

普通 Windows/无硬件测试构建：

```powershell
cd D:\Go\workspace\gin\vdm-server
go test ./...
go vet ./...
```

Ubuntu 海康硬件构建：

```bash
cd /mnt/d/Go/workspace/gin/vdm-server
export HIKVISION_SDK_SOURCE=/mnt/d/Go/workspace/demo/third_party/hikvision/HCNetSDKV6.1.11.30
bash scripts/build-hikvision.sh
```

必须使用 `-tags hikvision` 和 CGO。构建脚本会验证完整 SDK 动态库，不允许只拿一个 `libhcnetsdk.so` 或混入原 VDM 的旧版本库。

## Ubuntu 并行安装

```bash
export HIKVISION_SDK_SOURCE=/mnt/d/Go/workspace/demo/third_party/hikvision/HCNetSDKV6.1.11.30
sudo -E bash deploy/install-parallel.sh
```

默认部署：

```text
/opt/webmims/vdm-server-reproduced
HTTP/WebSocket  16662
HTTP-FLV        16663
systemd         webmims-vdm-reproduced.service
```

原版 `/cloud/biliver/vdm_server` 和根 Gin 均不会被覆盖。

## 不修改前端时的代理

本地 Vue 开发配置固定请求：

```text
https://192.168.1.186:28087/vdm/*
ws://192.168.1.186:81/ws
```

因此必须在真正拥有 `192.168.1.186` 的主机上配置反向代理。示例见 `deploy/nginx-vdm-no-frontend-change.conf.example`。在其他 IP 的本机启动 16662 不能让该前端自动改连。

完整接口、数据缺口和硬件维护说明见 `docs/hardware-integration.md`；实际验证记录见 `docs/verification.md`。
