# WebMims VMS（ZLMediaKit）

本目录是现有 WebMims 的独立实时视频控制服务。公开 HTTP 路由和响应字段保持兼容，媒体层固定使用 Ubuntu 中的 `live-server1`（ZLMediaKit）。

## 实时链路

```text
摄像机 RTSP -> VMS 调用 live-server1 拉流代理 -> ZLMediaKit
                                                  |- RTSP：AI 拉流/推流
                                                  |- HTTP-FLV：现有前端播放
                                                  `- HLS：兼容播放
```

VMS 不启动外部转封装子进程。普通视频由 ZLMediaKit 原生 RTSP 拉流代理处理，DELETE 请求和 VMS 退出时会删除对应代理。

## 兼容接口

- `POST /vms/video`、`DELETE /vms/video`
- `POST /vms/live`、`DELETE /vms/live`
- `POST /vms/analysis`、`DELETE /vms/analysis`
- `GET /vms/status`
- `GET /vms/health`

普通视频响应继续包含：

```json
{
  "url": "rtmp://媒体地址/live/流名",
  "httpFlv": "https://播放地址/live/流名.flv",
  "hls": "https://播放地址/live/流名.m3u8"
}
```

AI 分析响应在上述字段之外增加 `inputRtspUrl` 和 `outputRtspUrl`。AI 从输入地址拉流，并将处理结果推到输出地址。

## 配置

默认配置是 `config/server.json`，可用以下环境变量覆盖部署地址：

- `VMS_CONFIG`
- `VMS_SERVER_IP`、`VMS_SERVER_PORT`
- `VMS_DEVICE_FILE`
- `VMS_MEDIA_CONTROL_BASE`
- `VMS_PAAS_PUSH`、`VMS_PAAS_PUSH_LAN`
- `VMS_PAAS_PULL`、`VMS_PAAS_PULL_LAN`

`media.backend` 只允许 `zlmediakit`。`source.deviceFile` 保存受控设备源和分析模型映射；生产配置默认不接受请求体自带源地址。

## 构建与启动

```powershell
cd D:\Go\workspace\gin\vms-server
go test ./...
go build -o vms-zlmediakit.exe ./cmd/vms
powershell -ExecutionPolicy Bypass -File .\deploy\start-with-zlmediakit.ps1
```

正式默认端口为 `16634`。启动脚本会保持 Ubuntu 实例运行、同步 ZLMediaKit 对外地址，并把浏览器播放入口设置为 `https://127.0.0.1:39088`。

## 边界

- Vue、根 Gin API 和数据库结构不在本目录修改范围内。
- 历史录像仍属于 VDM 独立链路，不由本实时视频服务处理。
- 错误响应 code 继续保留既有名称，以免调用方兼容性受影响。
