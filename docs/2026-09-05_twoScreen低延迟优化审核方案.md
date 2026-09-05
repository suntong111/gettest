# twoScreen 低延迟优化方案（待审核）

日期：2026-09-05。范围：实时视频、前端源码及播放器参数保持不变。本次只读检查并编写方案，未修改摄像机、后端或运行配置。

## 1. 结论与建议

建议先做“实际播放子码流的低延迟编码 + 分段测量”，再根据结果决定是否改 Live 的首包处理。现有链路已经是 RTSP 原生拉流转 HTTP-FLV，无需增加 FFmpeg 转码，也不应切回旧版 Live。

**不能承诺仅靠服务端配置就将所有场景稳定压到 1 秒以内。** 当前前端允许最多约 3 秒的缓冲领先量才触发追帧，服务端无法主动修改浏览器的播放位置。3 秒是触发阈值，并非强制固定缓存 3 秒，也不是端到端延迟上限。

用户观察到约 3 秒或更高延迟；本次未用同一时钟完成玻璃到玻璃测量，尚不能将这 3 秒归因于某一层。以下区分已验证事实与待验证假设。

## 2. 实际代码链路与证据

| 编号 | 证据及位置 | 发现 | 对应实施路径 |
|---|---|---|---|
| E1 | `webconfigurationproject-main/src/views/two-screen/cpns/player.vue` 引用 `@/components/player`；`components/player/src/player.vue:35` 默认 `subType='sub'`，41–42 行播放返回的 `httpFlv` | twoScreen 普通播放默认请求子码流，使用 HTTP-FLV，不是 HLS | P1 调整实际子码流，不能只调整主码流 |
| E2 | `webconfigurationproject-main/src/components/video-player/src/video-wrap/video-wrap.vue:79`，88 行 `delay > 3`，90 行 `currentTime = bufferedEnd - 0.5` | 浏览器缓冲领先量超过 3 秒才追到缓冲末尾前 0.5 秒；此值不包含采集到缓冲末端的上游延迟 | P0 测量浏览器领先量；P4 明确服务端优化边界 |
| E3 | 同文件 114 行 `enableStashBuffer:false`，`lazyLoad:false`；内置 `js/mpegts.js` 默认 `liveBufferLatencyChasing:false`，统计间隔 600 ms | 已关闭 IO stash；自定义追帧按统计事件触发，不是逐帧控制；后向清理不是追帧 | 不把“关闭 stash”当新增优化，不把清理已播放缓存当降低当前延迟 |
| E4 | `live-server1/internal/zlm/client.go:94` 的 `AddPull` 调用 `addStreamProxy`，开启 RTMP/RTSP/HLS；仓库配置 `rtpType:0` | 普通实时视频原生拉流转封装；HLS 开启不等于 FLV 必须等待 HLS 切片 | 不改 HLS 切片时长作为 FLV 优化 |
| E5 | Ubuntu 实际 `/etc/nginx/sites-enabled/webmims-zlm-parallel.conf`：39088 → 19001，`proxy_buffering off`、`proxy_request_buffering off` | 当前媒体出口已关闭响应缓冲 | 不重复宣称关闭 Nginx buffering 可以省掉 3 秒 |
| E6 | systemd 实际启动参数 `-c /etc/webmims/live-server1/config.ini`；文件内 `general.mergeWriteMS=0`、`protocol.paced_sender_ms=0`、`protocol.modify_stamp=2` | 已关闭合并写和平滑发送；这是磁盘配置观察，实施前需以运行 API 白名单字段核对有无热更新覆盖 | 保留现值；不能改 `/opt/.../bin/config.ini` 后误以为生效 |
| E7 | `live-server1/internal/compat/media_proxy.go:54` 的 `correctFLVTrackFlags`，最多读取 8 个真实媒体标签或 512 KiB 后放行；满足真实音视频均出现可提前结束 | 音视频轨道修正会产生首包等待，纯视频尤其受帧率影响；没有墙钟截止条件 | P2 测量首包，再决定是否修改，不能直接删除轨道修正 |
| E8 | Ubuntu ZLM 源码提交 `9f90548a67df0a9f1425a1c884186bf48eb7be21`；`src/Rtmp/FlvMuxer.cpp:48` 用 `getRing()->attach(poller)`；配置 `rtp_proxy.gop_cache=1` | FLV 读取媒体环形缓存；`rtp_proxy.gop_cache` 属于 RTP 级联功能，不是 HTTP-FLV 缓存开关 | P1 缩短源 GOP；不盲改这个同名配置 |

代码支持的链路：摄像机子码流 RTSP → ZLM 原生拉流 → ZLM HTTP-FLV → Live 19001（路径及轨道标志兼容）→ Nginx HTTPS 39088 → mpegts.js/MSE → video。Gin/VMS 负责发起播放和返回地址，不逐帧转发视频。

该链路针对返回 39088 地址的普通复现视频；审核后测量时须核对实际网络请求，排除旧 VMS 地址、AI 分析流或历史录像链路。

## 3. 执行方案

### P0：先记录基线，定位延迟在哪一段

1. 选一台当前 twoScreen 正在播放的摄像机，记录实际请求 `subType` 和返回 FLV 地址，敏感 URL 不进入报告。
2. 摄像机拍摄带毫秒的运行秒表，同一张照片同时拍到真实秒表和播放屏幕。对差值测量，不直接比较未同步的摄像机 OSD 与电脑时钟。
3. 保持现有页面，分别单路、多路运行；在开播后 10 秒、1 分钟、10 分钟和 30 分钟记录延迟及卡顿。首次出画时间另列，不能混作持续延迟。
4. 浏览器开发者工具只读记录各 video 的 `buffered.end - currentTime`、丢帧数据和实际流地址。诊断读取不修改项目或播放器参数。
5. 用相同低缓冲测试播放器分别对照摄像机 RTSP、ZLM RTSP 和最终 FLV；记录播放器设置，不能将播放器自身默认缓存差异归因于服务器。对照连接只用于测试，不替换页面协议。

判定：如果源 RTSP 已慢，先处理摄像机；如果页面的缓冲领先量接近 2–3 秒，上游优化无法消除这部分；如果只在多路出现并随时间增长，重点检查解码负载、丢帧和带宽；如果重新开播立即改善又逐渐变慢，优先怀疑积压而非固定编码延迟。

### P1：优先调整实际子码流编码（建议首轮批准）

只选一台设备试验，先导出其编码配置。通过设备管理页或已确认的设备接口修改实际使用的子码流，不自动改全部摄像机。

| 项目 | 建议试验值 | 原因及代价 |
|---|---|---|
| 编码 | H.264；关闭 H.264+/智能编码（设备支持时） | 降低长动态 GOP 等因素的不确定性；码率可能增加 |
| 帧率 / IDR 间隔 | 先 25 fps、25 帧 IDR，或 20 fps、20 帧 IDR，即约 1 秒 GOP | 缩短等待可解码关键帧及加入缓存流时的历史跨度；不能保证稳态延迟等于 GOP |
| 更短 GOP | 第一轮仍慢时，试约 0.5 秒 IDR | 增加关键帧开销，必须复测码率、画质和丢包 |
| B 帧 | 支持时关闭，使用 IP 编码结构 | 减少帧重排等待；先确认真实编码输出，不能仅看配置名 |
| 分辨率 / 码率 | 保留当前分辨率开始；多路解码或带宽不足时再下调 | 不凭空规定统一码率；避免在带宽不够时增加 fps/GOP 负载 |

修改后关闭并重新打开这一台页面流，验证实际输出帧率、IDR 间隔和 B 帧情况。记录前后同样时刻的延迟、码率、画质和卡顿。没有设备当前编码实测值，因此这些是试验目标，不是已经发现的错误配置。

### P2：仅在首包测量证明有收益时优化 Live

保留轨道标志修正：现有代码明确处理 ZLM 声明音轨但没有真实音频时 mpegts.js 等待的问题。直接绕过 19001 或将 Nginx 指向 18080 可能重新造成无画面。

先给 `correctFLVTrackFlags` 增加可控诊断，记录探测耗时、真实媒体标签数及字节量，不记录源密码。无缓存且纯视频时，8 标签等待量级可能接近数个帧间隔，不能据此声称就是 3 秒；有 GOP 缓存时这些标签可能立即到达。

如果证实探测是显著首包瓶颈，再设计“已验证且与当前流生命周期绑定的轨道信息 + 首包探测回退 + 可取消的总时间预算”。时间预算必须能中断阻塞读取，不能只在循环顶部判断时间；超时或信息不足应受控失败/回退，不能猜测音轨。保留无音频、正常音视频、延迟音频、断流测试。此阶段另出代码变更，不作为首轮必须项。

这主要优化首包，不能修复浏览器播放十分钟后积累的缓存。`ContentLength=-1` 的流式响应通常已触发 Go ReverseProxy 即时刷新，不将单独设置 `FlushInterval=-1` 当作未经验证的秒级收益。

### P3：网络和 ZLM 参数只做有证据的试验

- 保留 `mergeWriteMS=0`、`paced_sender_ms=0` 及现有 Nginx 无缓冲配置。实施前查询运行配置白名单，不打印 API secret。
- RTSP TCP 作为首轮基线。仅在证实 TCP 重传/阻塞且 UDP 路径可用时，对单路比较 UDP；UDP 可能减轻重传等待，也可能引入丢包花屏，不是无条件更快。
- 不把 `rtsp.lowLatency=1` 当解决 HTTP-FLV 三秒延迟的核心措施：本版注释定位为 RTSP 转发减少约一帧缓存。`rtp.lowLatency` 是 RTP 打包选项，H.264 多 slice 存在兼容性风险。
- 不改 `rtp_proxy.gop_cache` 期待关闭 FLV GOP 缓存，不增加未在本版源码验证的 `?gop_cache=0` 参数。
- 若源 GOP 无法改且仍需改变 FLV 加入缓存行为，需要专门修改并测试 ZLM 的 FLV 读取策略，处理关键帧、SPS/PPS、音轨和首屏等待；不纳入首轮。

### P4：验收与不改前端的边界

首轮建议试验目标：同一环境下端到端延迟中位数较基线降低至少 30%，争取达到 1–1.5 秒；这不是效果承诺。每组固定时刻采至少 20 个样本，报告中位数、P95、最大值，并持续播放 30 分钟观察增长趋势。多路也需验收，不能只测单路空载。

若无法达到目标，应报告剩余延迟的分段证据：当浏览器自身领先量仍有 2–3 秒时，在保持前端不变的约束下，不能保证长期稳定小于 1 秒。未来如果要求更严格，需要单独审核播放器追帧策略或 WebRTC；后端返回 WebRTC 地址并不能让当前 FLV 播放器自动兼容。

## 4. 变更及回滚范围

首轮只批准 P0 测量和 P1 单台子码流调整即可；不改 Vue、Gin 业务逻辑、数据库映射、VDM/NMM，也不重启全部媒体服务。设备编码修改可能中断该码流，并影响共享该码流的其他使用者，应安排试验时段。

回滚：恢复导出的该设备子码流配置，关闭并重新打开测试流，复测画面与延迟。如果之后进入 P2/P3，分别备份 Live 二进制、配置及 Nginx 配置；每次只改一个变量，按变更项恢复并只重启受影响服务。重启 ZLM 会断开其承载的所有流，首轮不需要这样做。

## 5. 本次检查与复核入口

本次完成：twoScreen 组件调用链、内置播放器参数、Live 拉流和 FLV 首包处理、Ubuntu 实际服务启动配置、Nginx 媒体代理、部署目录的 ZLM 源码版本。未完成：实际浏览器缓冲采样、摄像机编码读取、光学端到端延迟测量、任何优化后的效果测试。部署目录源码不等于对运行二进制做了逐字节版本证明。

Ubuntu 只读复核命令：

```bash
systemctl show webmims-live-server1-zlm -p ExecStart
grep -nE '^\[|mergeWriteMS|paced_sender_ms|lowLatency|gop_cache' /etc/webmims/live-server1/config.ini
grep -nE 'listen|location|proxy_pass|buffer' /etc/nginx/sites-enabled/webmims-zlm-parallel.conf
git -C /opt/webmims/live-server1/src/ZLMediaKit rev-parse HEAD
```

官方辅助参考（参数结论优先以本地部署版本为准）：

- [ZLMediaKit 配置解释](https://docs.zlmediakit.com/guide/media_server/config_file.html)：合并写存在延迟代价及相关参数定义。
- [官方配置说明](https://github.com/ZLMediaKit/ZLMediaKit/blob/master/conf/readme_en.md)：`rtp_proxy.gop_cache` 用于 RTP 级联，不控制对外直播秒开缓存。
- [官方配置源码](https://github.com/ZLMediaKit/ZLMediaKit/blob/9f90548a67df0a9f1425a1c884186bf48eb7be21/conf/config.ini)：对照当前部署源码提交查看参数含义。

审核建议：先同意“测基线 + 单台子码流约 1 秒 GOP/无 B 帧试验”，根据数据再决定是否改 Live；不要先批量调整所谓低延迟开关。

## 6. 用户授权后的第一轮服务端试验

用户随后要求保持前端不变、先调整其他部分试用。已通过 ZLM API 将 `general.wait_add_track_ms` 从 3000 改为 500 毫秒，运行值回读确认。原值保存在项目 `.cache/track-wait-trial.json`（不包含 secret）。没有调整摄像机，也未改播放器或业务代码。

依据：部署版 `src/Common/MediaSink.cpp` 中，单轨道尚未确认完成时会等待该窗口。若协议已经声明完整轨道数量，则跳过等待，因此本试验可能对当前 RTSP 无明显收益；不能把参数减少量当作实际延迟减少量。较短窗口也可能忽略较晚加入的轨道，测试需关注原本有音频的其他流。

这是全局轨道发现参数，对之后进入该条件的流生效；现有已就绪流不因此追帧。请关闭测试画面，确认该路上游会话结束后重新开流再比较；仅刷新页面如果复用了上游会话，不足以验证该参数。无需为此重启全部 ZLM 流。

回滚命令（PowerShell）：

```powershell
wsl -d Ubuntu-24.04 -u root -- python3 /mnt/d/Go/workspace/gin/live-server1/scripts/trial-track-wait.py --restore
```

实际延迟是否改善仍待用户测试；若无改善应回滚本试验，不叠加更多未经定位的参数。
