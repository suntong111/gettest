# VDM 海康硬件复现验证记录

验证日期：2026-08-26（Asia/Shanghai）

## 修改边界

- Vue/TypeScript/JavaScript：未修改。
- 根 Gin：只删除之前误加的 `internal/playvoice`、VDM 配置、初始化参数和 `/vdm/playvoice` 路由；原有设备、区域、语音文件、twoScreen CRUD 与 RBAC 均保留。
- 独立 VDM：硬件功能全部写在 `D:/Go/workspace/gin/vdm-server`。

## 已完成验证

根 Gin：

```text
go test ./...  PASS
```

独立 VDM 默认构建：

```text
go test ./...  PASS
go vet ./...   PASS
```

Ubuntu CGO 竞态检测：

```text
go test -race -tags hikvision ./internal/device ./internal/voice ./internal/media ./internal/playback ./internal/ws ./internal/server
PASS
```

Ubuntu 24.04 / Go 1.22.2 / g++ 13.3：

```text
CGO_ENABLED=1 + -tags hikvision
全部 Go 测试 PASS
海康 HCNetSDK 头文件编译 PASS
libhcnetsdk.so 链接 PASS
bin/vdm-server-linux-amd64 构建 PASS
```

运行时使用完整 `HCNetSDKV6.1.11.30/库文件` 设置 `LD_LIBRARY_PATH` 后：

```text
VDM HTTP     127.0.0.1:17662 启动成功
VDM HTTP-FLV 127.0.0.1:17663 启动成功
SDK 初始化日志无 disabled/error
POST talk 空设备 -> 400 + 原兼容错误文案
```

本次没有拿未知设备账号主动登录或播放，避免在未确认设备和现场音量的情况下操作硬件。真实设备成功标准见 `hardware-integration.md`。

## Ubuntu 安装依赖

- 海康：用户提供的完整 Linux x86-64 `HCNetSDKV6.1.11.30`。
- ffmpeg：Ubuntu 包，用于历史 PS 码流转封装为 FLV；H.264 默认 `copy`，不依赖用户单独提供的 `libx264.so.161`。
- `libdarknet.so` 未安装到 VDM，它是 AI 推理库。

实际安装版本：`ffmpeg 6.1.1-3ubuntu5`。

## 最终并行部署结果

```text
webmims-vdm-reproduced.service active
最终进程 PID（部署时）1525708
16662 HTTP/WebSocket 健康
16663 HTTP-FLV 健康
libhcnetsdk.so -> /opt/webmims/vdm-server-reproduced/lib/hikvision/libhcnetsdk.so
VDM-Manager.service（原版）active
```

最终 `scripts/smoke.sh` 通过：PCM 上传/列表/删除、三个方法的空设备真实错误、playback 时间真实错误、HTTP-FLV 健康检查，以及无活动硬件会话时 `/ws` 返回 409（不再做假回环）。另以本机无服务端口 `127.0.0.1:1` 安全验证海康登录路径，接口真实返回 SDK `code=7`，服务保持 active。

## 当前外部阻塞

- 前端开发代理目标 `192.168.1.186:28087` 当前超时；必须在 `.186` 主机部署 Nginx 代理，不能通过修改前端解决。
- 数据库现有海康设备多使用 `port=80`（ONVIF）。VDM 后端在不改数据的前提下把 80/443 映射为配置项 `hikvisionSdkPort=8000`；若具体设备 SDK 端口不同，应只改 VDM 配置。
- 尚未获得完整大华 Linux SDK 头文件和语音 demo，因此大华返回明确未支持错误。
