# live-server1 安装与验证记录

> 本文在执行安装和联调后填写真实结果。未执行或未通过的项目不得写成完成。

## 1. 设计值

- Ubuntu：WSL `Ubuntu-24.04`，x86_64；
- ZLMediaKit：官方提交 `9f90548a67df0a9f1425a1c884186bf48eb7be21`；
- 编译：Release，`ENABLE_FFMPEG=OFF`、`ENABLE_WEBRTC=OFF`、`ENABLE_TESTS=OFF`；
- 安装目录：`/opt/webmims/live-server1`；
- systemd：`webmims-live-server1.service`；
- RTSP：`8554`；
- HTTP/API：`18080`；
- RTMP 兼容：`11935`；
- RTP proxy：`12000`，动态范围 `32000-32999`。

## 2. 执行结果

待安装后填写。

## 3. 真实相机代理结果

待基础服务通过后测试。测试时不得在文档中记录摄像机明文密码、完整带凭据 RTSP URL 或 ZLM API secret。

## 4. 未完成边界

在 VMS 和 Nginx 获得修改确认前：

- `/webMims/video` 仍走现有 VMS/FFmpeg/LiveGo；
- 前端仍使用现有 `29088` LiveGo 上游；
- 新 ZLM 只是并行运行，尚未进入正式业务调用链；
- AI 的输入/输出 RTSP 地址尚未由 Go 下发；
- VDM 历史回放仍使用自己的 FFmpeg，尚未迁移。

