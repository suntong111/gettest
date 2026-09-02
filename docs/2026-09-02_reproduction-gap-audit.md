# gin 项目 vs 原版 5 个 Upgrade 包 —— 复现差异 / 缺失 / 复现错误 审核报告

> 生成时间：2026-09-02
> 审计对象：当前 `D:/Go/workspace/gin`（复现版） vs 5 个原版部署包
> 原版包（已解包于 `.tmp_upgrade_inspect/<svc>_Upgrade/src/<svc>/`）：
> `live_server` / `vms_server` / `webMims_server` / `nmm_server` / `vdm_server`
> 比对依据：原版是**编译部署产物（无 Go 源码）**，功能面只能靠 swagger `server.json`、库表 `server.sql`、部署脚本 `shell/*.sh`、配置 `server.conf` 还原；复现版靠 gin 源码逐文件核对。

---

## 0. 先说最重要的三件事

1. **原版 5 个包都是二进制部署产物，没有源码**。所以"差异"是通过 API 契约 / 库表 / 启动脚本还原出来的，个别深层逻辑无法 100% 对拍，但接口面、部署面、链路面是可靠的。
2. **`webMims_server` 包里的 `server.json` 不是主监控后端契约，而是包内「ADU 融合通信」子服务的契约**（basePath `/ems/`，tags: group/member/phone/record/dispatch/face）。gin 的 `webmims-api` 复现的是主监控后端（设备/报警/区域/视频/分屏/屏显/AI/GB28181 节点），**二者在 swagger 上零重叠**——这不是你没复现，而是这份材料本身不含主后端契约，需要另找主后端 swagger 才能逐接口核对。
3. **ZLM 化改造整体方向正确（push→pull 架构替换），但有 2 处必须上线前修掉的硬伤**：live-server1 对外播发的 RTMP 地址指向死端口(10000)，以及 `paas.push` 写死 `127.0.0.1`。详见第 6 节。

---

## 1. 服务映射总览

| 原版包 | gin 复现模块 | 复现度 | 主要风险 |
|---|---|---|---|
| live_server（媒体中枢 LSS，livego 二开） | `live-server1`（ZLM 化）+ 遗留 `live-server` | 中高（播放面高，摄取/录像/鉴权缺） | 端口矛盾、无鉴权、RTMP 不监听、录像缺失 |
| vms_server（视频管理/流控制/GB28181） | `vms-server` | 中（控制面有，国标/DB/守护缺） | GB28181 未实现、推流目标重定向、debug/log 缺 |
| nmm_server（双IP主备/语音/网管） | `nmm-server` | 中（外壳+主备有，总线/SDK/特征缺） | 大华 SDK、AMQP 语音总线、zimg、特征比对缺 |
| vdm_server（海康/大华设备接入+回放+对讲） | `vdm-server` | 中高（海康真集成+对讲有，大华/总线缺） | 大华 SDK、AMQP、zimg、extraction 缺；FLV 换 ffmpeg |
| webMims_server（主监控后端+前端） | `webmims-api`(`internal/`+`cmd/server`) + `webconfigurationproject-main`(前端) | 高（主后端功能面宽） | swagger 错配、aiintegration 未接线、表名前缀 mims/mss 风险 |

> 注：`ai-server` 在 5 个原版包里**没有对应物**——它是你单独对接 AI 部门的新服务，不在本次"复现差异"范围内（其契约问题见另一份 `2026-09-02_ai-server-contract-audit.md`）。

---

## 2. live_server → live-server1（ZLM 化，**重点**）

### 原版真实能力（二进制符号还原，非仅 swagger）
- RTMP 摄取 `10000`、HTTP-FLV `10001`、HLS `10002`（livego 二开 `aiengine-lss`）
- 管理/控制 `10003`（硬编码，不在 server.conf）：`/control/pull`、`/control/push`、`/control/record`、`/stat/livestat`
- 调试 REST `6670`：`/zms/debug/{test,log,release}`
- 录像：`/storage/%s/%d.ts` + SQLite `server.db`
- 鉴权：`X-Subject-Saas`
- swagger 声明的 `/zms/region` **二进制里根本没实现**（无 region 符号），属空头声明，不算回归。

### 已正确复现（live-server1）
- `/stat/livestat`、`/control/pull`、`/control/push`（`internal/compat/manage.go`）
- `/zms/debug/{test,log,release}`（`internal/compat/admin.go`）
- 旧播放路径 `/live/{s}.flv`、`/live/{s}.m3u8` → ZLM `.live.flv` / `{s}/hls.m3u8`（含 TS 相对路径重写 `media_proxy.go`）
- FLV 头 track flag 修正（解决 mpegts.js 无音轨永久等待，属正向增强）
- ZLM 客户端 `addStreamProxy/delStreamProxy/addStreamPusherProxy/getMediaList`（`internal/zlm/client.go`）

### 复现错误 / 链路风险（上线前必修）
1. **RTMP 地址自相矛盾（硬伤）**：`live-server1/config/server.conf:11` `rtmpAddr:0.0.0.0:10000` 且 `:23` `rtmpPublicBase:rtmp://127.0.0.1:10000`，但 `cmd/live-main/main.go:42-43` **只 Listen HTTPFLV/HLS/manage/admin，RTMPAddr 从不监听**（仅 `config.go:72` 校验）。ZLM 真实 RTMP 是 `runtime.env:4` 的 **11935**。默认配置下对外播发的 RTMP 地址指向死端口。（`server.parallel.conf` 里写的 11935 才是对的，部署装的是 parallel 版。）
2. **vms push→10000 已不成立，且不经过 live-server1 数据面**：`vms-server/config/server.json:10-11` 已改为 `127.0.0.1:11935`（ZLM 直连），摄取模型从 push 改成 pull（`vms-server/internal/live/zlmediakit_launcher.go` 调 `/control/pull`）。live-server1 只在**控制面**中转 vms↔ZLM，不在数据面。
3. **`paas.push` 写死 `127.0.0.1`**：`vms-server/internal/live/service.go` 用它拼返回给前端的播放 URL，远端不可路由。
4. **鉴权缺失**：`admin.go` 无 `X-Subject-Saas` 校验，6670/16671 裸奔；ZLM 侧也未配 hook 段，RTSP/RTMP 推流播放无鉴权。
5. **`/control/record` 未实现**：录像、`/storage/*.ts`、SQLite/MySQL 持久化全部缺失（需确认业务是否真废弃录像）。
6. **反向代理全量透传**：`media_proxy.go` 用 `NewSingleHostReverseProxy` 把 ZLM 18080 整个 HTTP 面（含 `/index/api/*`、下载/快照根）暴露出去，应缩小暴露面。
7. **只支持带凭据 RTSP 源**：`internal/control/controller.go` 强制 `scheme==rtsp` 且必须有 user+password，RTMP/GB28181/无密码源一律拒绝；`app` 必须等于配置值，改 `zlmediakit.app` 即失效。

---

## 3. vms_server → vms-server

### 原版功能域（basePath `/vms`）
- 调试：`PUT /vms/debug/log`、`GET /vms/debug/test`
- 流控制：`POST /vms/live`（开流）、`DELETE /vms/live`（停流）
- 背景：`/vms/analysis`（AI 对接）、GB28181 国标接入（conf 内 public/internal ip + rtp 20000–30000）、DB 层（`s_adu_*` 表族）

### 已复现
- `POST/DELETE /vms/live` → `internal/server/router.go` → `live/handler.go` OpenLive/CloseLive（✓）
- `GET /vms/debug/test` 存在但为桩（无逻辑、未鉴权）

### 未复现 / 缺失
- `PUT /vms/debug/log`：**完全缺失**
- **GB28181 国标接入整体缺失**：conf 仅留 `gb28181` 结构体，`config.go` 无任何 SIP 注册/RTP 收流代码（grep 证实），国标设备接入没实现
- **DB/持久化层缺失**：无 model 包、无 DB 驱动（grep 无 sql/gorm）
- 部署守护：原版 `VMS-Manager.sh`+`vms-keeper.sh`，gin 仅 `deploy/start-with-zlmediakit.ps1`

### 复现错
- **推拉流目标重定向（架构变更）**：原版 `paas.push=127.0.0.1:10000`(RTMP 推 live)、`pull=https://192.168.1.234:28088`；gin 改为 `push=127.0.0.1:11935`、`pull=https://127.0.0.1:39088`、`media.backend=zlmediakit`、`media.controlBase=http://127.0.0.1:19003`。即"VMS 主动推 RTMP 给 live"→"委托 ZLMediaKit 经 live-server1 `/control/pull` 从设备拉流"。`paas.push` 实际只用于拼返回 URL，未被 launcher 用作推流目标。11935 非 ZLM 标准 1935（你们自定义为 11935，需确保 ZLM 配置一致）。
- gin 自增 `/vms/video`、`/vms/analysis`、`/vms/status`（其中 analysis 对应 AI 对接，video/status 为新增）

---

## 4. nmm_server → nmm-server

### 原版真实功能（二进制符号；`server.sql` 是误导性的 adu 复制模板，真实持久化在 SQLite `voicefile` 表）
- 共同 API：`/vdm|/vms...` 语音文件、播放、回放、特征提取；`/auth`
- **nmm**：双 IP 保活/主备切换（`s_mims_standby_ip` + ping）、AMQP(mqx)、zimg 客户端；**无海康/大华 SDK、无 FLV**
- **vdm**：真 cgo 海康/大华 SDK（回放/下载+对讲，无 RealPlay 实时）、进程内 `libflv.a`、ws 广播、mqx 语音总线、zimg

### 已复现
- 路由外壳与错误格式（`nmm-server/internal/server/server.go`、`vdm-server/internal/server/server.go`）
- voicefile 增删查、8M/2M 限额
- **海康 SDK 真集成（非桩）**：`third_party/hikvision/include/HCNetSDK.h` + `device/hikvision_bridge_linux.cc` + `hikvision_linux.go`（build tag `hikvision`，stub 降级）
- 语音对讲：`voice/service.go` Talk/Broadcast/Filecast + `device/g711.go` + `ws/hub.go`
- 回放→FLV：`playback/service.go` + `media/server.go /live/{id}.flv`
- nmm 双 IP 监测：`logic/service.go` 查 `s_mims_standby_ip` + ping

### 未复现 / 缺失
- `/auth` 两边都没实现
- **大华 SDK 全缺**：`device/driver.go` 显式 unsupported（原版有 `lib/dh/*.so`）
- **mqx/RabbitMQ 语音总线**（原 `PushVoiceData/PopVoiceData`）：两个 go.mod 均无 amqp
- **zimg 客户端**（zimg:4869）
- `extraction/sample/match/matches` 空返回（原版有 `PostExtract`）
- nmm 的 `KillallCmd`、`initDevice`、下载进度未复现

### 复现错
- **存储降级**：voicefile 原 SQLite/MySQL → 复现改 **JSON**（`vdm-server/config/server.json data.metadataFile`、`nmm-server` service）
- **FLV 实现换栈**：原进程内 cgo `libflv.a` → 复现改**外挂 ffmpeg 子进程**（`playback/service.go`，新增运行时依赖，`-f mpeg` 硬假定 PS 流）
- **端口整体偏移**：6662/6663→16662/16663、6666→16666，与原 `pull=...:6663` 契约不一致（前端若按原端口拉流会失败）
- 海康端口被强覆盖：`device/driver.go` `item.Port = m.hikSDKPort`（默认 8000），忽略设备表端口
- 私自新增 `/health`、`/healthz`（原版无）
- nmm `extraction` 恒返回 `extrace not support`，原版仅在类型不支持时才返回

---

## 5. webMims_server → webmims-api（主监控后端）

### 关键错配
- 包内 `server.json` 是 **ADU 融合通信子服务**契约（basePath `/ems/`，group/member/phone/record/dispatch/face），**不是主监控后端**。gin `webmims-api` 复现的是主后端（device/area/alarm/behavior/video/screen*/ptz/vmsnode/auth… 约 30 包，basePath `/webMims`）。**二者 swagger 零重叠**，无法据此逐接口核对——需另取主后端 swagger。
- 原版库表 `s_mss_*`（mss），gin 用 `s_mims_*`（mims）（device/area/homepage repository）。**若连原库，查表会失败**，需在迁移/代码里统一前缀。

### 已复现（主后端宽功能面）
- 设备(device)、区域(area)、报警查询(alarmquery)、行为任务(behaviorjob)、视频/分屏(video/videosplit)、屏显(screen*)、PTZ/预置位(ptz/preset/auxiliary ONVIF)、VMS 节点(vmsnode)、用户权限(auth/useradmin) 等大量域。

### 未复现 / 缺失
- **`internal/aiintegration` 包存在但 router 未注册**（死代码）：`internal/router/router.go` 导入列表与 `cmd/server/main.go` 均未挂载，AI 对接接口未暴露。
- **GB28181 不在 webmims-api**：gin 仅 ONVIF + VMS 点播；GB28181 信令在同级 `vms-server`/`live-server1`，但 vms-server 也未真正实现（见 §3）。
- ADU 融合通信域（group/member/phone/dispatch/face）整体未复现（但属于子服务，可能不在本期范围）。

### 复现错
- 表名前缀 `mims` vs 原 `mss` 不一致（连原库风险）。
- aiintegration 未接线（要么注册路由，要么明确本期不做）。

---

## 6. ZLM 链路专项（你最关心的"复现错"）

**原版链路**：`设备 → vms_server(push RTMP) → live_server(rtmp 10000 / flv 10001 / hls 10002) → 前端拉流`
**复现链路**：`设备 → ZLMediaKit(rtsp 8554 / rtmp 11935) → ZLM 服务 flv/hls → 前端`；`vms_server` 经 `live-server1(/control/pull @19003)` 让 ZLM 从设备**拉流**（pull 模式，非原版 push 模式）。

评价：方向正确（push→pull 是更现代的架构），但：

| 问题 | 位置 | 严重度 |
|---|---|---|
| 对外 RTMP 地址写死死端口 10000（ZLM 实为 11935） | `live-server1/config/server.conf:11,23` | 🔴 高 |
| `paas.push` 写死 `127.0.0.1`，返回给远端的播放 URL 不可路由 | `vms-server/internal/live/service.go` | 🔴 高 |
| 管理/控制面 10003 未在 conf 体现，仅硬编码 | 原版；live-server1 用 19003 代之 | 🟡 中 |
| live-server1 不在数据面，仅控制面中转——需确认 vms 的 controlBase(19003) 真的打到 live-server1 而非直连 ZLM | `vms-server/config/server.json:27` | 🟡 中 |
| 录像 `/control/record` 缺失 | `live-server1/internal/compat/manage.go` | 🟡 中（若业务要录像） |
| 鉴权缺失（6670/16671 裸奔、ZLM 无 hook） | `live-server1/internal/compat/admin.go` | 🟡 中（内网可暂缓） |
| 反向代理全量透传 ZLM 18080 | `live-server1/internal/compat/media_proxy.go` | 🟡 中（安全面） |

---

## 7. 未复现清单（汇总，按服务）

- **live-server1**：RTMP 摄取监听、录像(`/control/record`+SQLite)、`X-Subject-Saas` 鉴权、TLS/license、`/zms/debug/test?level=video`
- **vms-server**：`PUT /vms/debug/log`、GB28181 国标接入、DB 持久化层、部署守护(keeper)
- **nmm-server**：`/auth`、大华 SDK、AMQP 语音总线、zimg、特征提取(extraction/sample/match)、KillallCmd
- **vdm-server**：大华 SDK、AMQP 语音总线、zimg、extraction/sample/match/matches、下载进度
- **webmims-api**：aiintegration 路由注册、GB28181、ADU 融合通信域、表名前缀统一(mss/mims)
- **全局**：5 个原版的 systemd/keeper 守护进程均未在 gin 侧复现（仅零散 ps1）

## 8. 复现错清单（汇总，按严重度）

🔴 高：
1. live-server1 RTMP 对外地址指向死端口 10000（应 11935）
2. vms `paas.push` 写死 127.0.0.1（返回 URL 不可路由）
3. webmims-api `aiintegration` 包未注册路由（AI 对接失效）

🟡 中：
4. live-server1 无 `X-Subject-Saas` 鉴权
5. live-server1 反向代理全量透传 ZLM
6. vdm/nmm 存储从 SQLite/MySQL 降级为 JSON
7. vdm FLV 从进程内 libflv 改为外挂 ffmpeg（新增运行时依赖）
8. nmm/vdm 端口整体 +10000 偏移，与原 `pull:6663` 契约不一致
9. 海康设备端口被强覆盖为默认 8000
10. webmims-api 表名前缀 mims vs 原 mss
11. vms GB28181 仅在 conf 留结构无实现

---

## 9. 建议下一步

1. **立刻修 ZLM 端口矛盾**：`live-server1/config/server.conf` 的 `rtmpAddr`/`rtmpPublicBase` 改为 11935（与 `runtime.env:4` 对齐）；或让 live-server1 真正 Listen RTMP 10000 做兼容层。
2. **`paas.push` 改为可配置外网地址**（不要 127.0.0.1），并在 `vms-server/internal/live/service.go` 用它拼返回 URL。
3. **把 `aiintegration` 注册进 `webmims-api` 路由**（或本期明确不做并删包）。
4. **统一表名前缀**：确认原库是 `s_mss_*` 还是 `s_mims_*`，迁移脚本与代码对齐。
5. **确认录像是否业务必需**；若要，补 live-server1 `/control/record` + 持久化。
6. **补充缺失 SDK/总线**（大华、AMQP、zimg）前先确认这些是否在本次交付范围——很多是"语音/特征"增强，主监控链路不依赖。
7. **补主后端 swagger**：当前 webMims_server 包不含主监控后端契约，需另找才能真正逐接口核对 webmims-api。

> 附：解包材料在 `D:/Go/workspace/gin/.tmp_upgrade_inspect/`，未提交 git。
