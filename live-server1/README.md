# live-server1：ZLMediaKit 原生 RTSP 媒体服务

该目录是与现有 `live-server` 完全并行的新项目。它不会覆盖或修改现有 LiveGo、VMS、VDM、Gin、前端与 Nginx。

## 当前目标

- ZLMediaKit 原生拉取摄像机 RTSP；
- 为 AI 提供原生 RTSP 拉流地址；
- 接收 AI 原生 RTSP 推流；
- 同一媒体流输出 HTTP-FLV/HLS，后续保持现有前端不改；
- 不启动 FFmpeg，不把 RTSP 转成 RTMP 后再进入媒体服务器；
- 为后续 GB28181 PS/RTP 保留原生接入能力。

锁定的 ZLMediaKit 官方提交记录在 `VERSION`。官方仓库没有正式 Release，因此不能使用会自动变化的 Docker `master` 当作可重复部署版本。

## Ubuntu 安装位置

| 内容 | Ubuntu 路径 |
| --- | --- |
| ZLM 二进制 | `/opt/webmims/live-server1/bin/MediaServer` |
| 锁定源码 | `/opt/webmims/live-server1/src/ZLMediaKit` |
| 运行配置和 API secret | `/etc/webmims/live-server1/config.ini` |
| HLS/Web 数据 | `/var/lib/webmims/live-server1/www` |
| systemd 服务 | `webmims-live-server1.service` |

## 并行端口

| 功能 | 端口 |
| --- | --- |
| 原生 RTSP 推流/拉流 | `8554` |
| HTTP API、HTTP-FLV、HLS | `18080` |
| RTMP 兼容 | `11935` |
| GB28181/RTP 代理固定端口 | `12000` |
| RTSP/RTP UDP 范围 | `32000-32999` |

这些端口不占用现有 LiveGo 的 `10000~10003`、`11000~11003` 和 Nginx `29088`。

## 安装

在 Windows PowerShell 中进入 WSL：

```powershell
wsl -d Ubuntu-24.04
```

在 Ubuntu 中执行：

```bash
cd /mnt/d/Go/workspace/gin/live-server1
sudo bash deploy/install-ubuntu.sh
```

安装脚本会：

1. 安装官方构建所需的 GCC、CMake、Git 和 OpenSSL 开发包；
2. 拉取并锁定 `VERSION` 中的官方提交；
3. 使用 `ENABLE_FFMPEG=OFF` 编译；
4. 创建低权限用户 `webmims-zlm`；
5. 生成随机 API secret；
6. 安装并启动独立 systemd 服务。

## 启动、停止和日志

```bash
cd /mnt/d/Go/workspace/gin/live-server1
bash scripts/control.sh status
sudo bash scripts/control.sh start
sudo bash scripts/control.sh stop
sudo bash scripts/control.sh restart
bash scripts/control.sh logs
bash scripts/control.sh follow
```

每次更换摄像机不需要修改或重启 ZLM。后续 VMS 会把该摄像机自己的 RTSP URL 动态传给 ZLM REST API。

## 基础验证

```bash
cd /mnt/d/Go/workspace/gin/live-server1
sudo bash scripts/smoke.sh
```

此检查只验证服务、端口、配置 API 和媒体列表 API。没有真实流时，媒体列表为空是正常情况，不伪造 publisher。

## 当前阶段不会做的修改

- 不修改 Vue 前端；
- 不修改 Gin `/webMims/video`；
- 不修改 VMS；
- 不修改 VDM；
- 不修改现有 LiveGo；
- 不切换 Nginx `29088`；
- 不停止任何现有服务。

ZLM 本身和真实摄像机代理验证通过后，再提交 VMS/Nginx 的待修改文件与接口差异供审核。

