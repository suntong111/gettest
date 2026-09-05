# twoScreen 视频延迟 3 秒+：代码定位与降延迟方案（待审核）

日期：2026-09-04　范围：`http://localhost:8080/#/twoScreen` 这条播放链路
口径：`[事实]` = 有代码/实测证据；`[推断]`；`[观点]`；`[待实测]`
**本次没有改任何代码、配置、相机或 Ubuntu 服务。** 这份是审核稿。

---

## 〇、一句话结论

`[观点]` **你看到的"3 秒多"和代码里写死的那个 `3` 是同一个数。**
twoScreen 用的全局播放器没有启用 mpegts.js 自带的追帧，而是自己写了一段
"缓冲落后超过 **3 秒**才跳一次"的逻辑。也就是说：**只要落后不到 3 秒，代码就允许它一直落后。**
稳态延迟因此会在 0.5s ~ 3s+ 之间来回爬，正好是你描述的现象。

先改这一处（4 行配置 + 删一段逻辑），再谈相机 GOP 和 ZLM。

---

## 一、本次实际确认的调用链

`[事实]` 在你本地页面上打开 `#/twoScreen`，页面正常加载（标题"工作面无护帮监控系统"、分屏 1/81、监控列表可展开）。链路逐层核对如下：

```
views/two-screen/cpns/player.vue          → play(channelId, deviceUuid)
  components/player/src/player.vue        → playRequest({uuid, subType:'sub'}) → 取 httpFlv
    components/video-player/src/video-wrap/video-wrap.vue   ← 真正的播放器在这里
      本地 mpegts.js（components/video-player/js/mpegts.js）
```

后端：

```
gin internal/video/logic.go  → 调 VMS(live-server1) 的 play
  live-server1 internal/zlm/client.go AddPull → ZLM addStreamProxy（拉相机 RTSP）
  live-server1 internal/compat/media_proxy.go NewFLVProxy → 前端拿到的 .flv 出口
    Nginx（proxy_buffering off，已确认干净）
```

`[事实]` 两个要点顺手确认掉：

- twoScreen **默认播的是子码流**（`player.vue:35` `subType = 'sub'`），所以"改子码流"这条建议对 twoScreen 已经生效，不用再提。
- twoScreen 用的是 **`components/video-player`（全局播放器）**，不是 `components/crud/.../video-player`。**只改 CRUD 那套对大屏无效**——之前的方案文档里这一点容易踩。

---

## 二、主因：全局播放器的追帧策略

`[事实]` `webconfigurationproject-main/src/components/video-player/src/video-wrap/video-wrap.vue:74-88`：

```ts
const statisticsInfoHandler = () => {
  const bufferedEnd = buffered.end(buffered.length - 1)
  const delay = bufferedEnd - videoRef.value.currentTime
  if (delay > 3) {                                  // ← 3 秒才动
    videoRef.value.currentTime = bufferedEnd - 0.5  // ← 跳到只剩 0.5s
  }
}
```

这段的行为是一个锯齿：延迟从 0.5s 慢慢涨 → 涨过 3s → 猛跳回 0.5s → 再涨。
**你截到的"3 秒多"就是锯齿的峰值。** `statistics_info` 默认约 600ms 触发一次，主线程忙时更久，所以峰值可能超过 3 秒。

`[事实]` 同一个文件 `:105-123` 的 mpegts 配置里，**没有** `liveBufferLatencyChasing`：

```ts
{
  enableStashBuffer: false,          // ✅ 对
  stashInitialSize: 128,             // ✅ 对
  autoCleanupMaxBackwardDuration: 3, // 清的是已播过的历史，跟延迟无关
  autoCleanupMinBackwardDuration: 2,
  enableWorker: false,
  fixAudioTimestampGap: true,        // ⚠️ 见 §三
  lazyLoad: false,                   // ✅ 对
  lazyLoadMaxDuration: 180,
  lazyLoadRecoverDuration: 30
}
```

`[事实]` 而本地这份 `mpegts.js` **本来就带追帧实现**（`mpegts.js:10823-10825` 默认 `liveBufferLatencyChasing:false / MaxLatency:1.5 / MinRemain:0.5`，`:12012-12021` 是 `updateend` 里的实现）。**功能是现成的，只是没打开，然后用一段更松的手写逻辑顶替了它。**

两者的差别不只是阈值 3 → 1.5：
- 手写那段挂在 `statistics_info` 上，**约 600ms 才看一眼**；
- 库内那段挂在 SourceBuffer 的 `updateend` 上，**每追加一段数据就看一眼**，压得住。

### 建议改法（审核用片段，不是完整替换）

```ts
{
  enableStashBuffer: false,
  stashInitialSize: 128,

  liveBufferLatencyChasing: true,      // 打开库内追帧
  liveBufferLatencyMaxLatency: 1.5,    // 超过 1.5s 追
  liveBufferLatencyMinRemain: 0.5,     // 追到剩 0.5s

  autoCleanupMaxBackwardDuration: 3,
  autoCleanupMinBackwardDuration: 2,
  enableWorker: false,
  fixAudioTimestampGap: false,         // 见 §三
  lazyLoad: false
}
```

**同时把 `statisticsInfoHandler` 里那段 `delay > 3` 的手动跳转删掉。**
`[观点]` 两套逻辑都改 `currentTime` 会互相打架——库内刚追到 0.5s，手写那套看到不足 3s 就不管，本身不冲突；但一旦以后调阈值，很容易出现"跳两次"的抖动。留一套。

`[待实测]` 1.5/0.5 是库的默认值，先按默认跑。稳定之后再试 1.0/0.3，**不要直接设 0**，弱网会变成一直跳帧。

`[观点]` 预期收益：**稳态延迟从 0.5~3s 的锯齿压到 0.5~1.5s 的锯齿，峰值直接砍掉约 1.5~2 秒。** 这是本文里成本最低、最确定的一项。

---

## 三、次因：`fixAudioTimestampGap: true` + 摄像头很可能没音轨

`[事实]` 全局播放器设了 `fixAudioTimestampGap: true`（`video-wrap.vue:115`）。这个开关的作用是：发现音频时间戳有空洞时，**插入静音帧填补**。

`[推断]` 监控 IPC 的子码流常常**根本没有音频轨**。没有音轨时这个开关不帮忙，反而参与时间戳重排，可能引入额外的时间基准漂移。

`[观点]` 建议改成 `false`，和 §二 一起改，一次验证。**但这一项是次要的**，别指望它单独带来秒级收益。

---

## 四、首帧慢的嫌疑：Go 兼容层的 FLV 探测

`[事实]` `live-server1/internal/compat/media_proxy.go:46-47`：

```go
const flvTrackProbeTags  = 8
const flvTrackProbeLimit = 512 << 10
```

`correctFLVTrackFlags` 在 `ModifyResponse` 里**先读完 FLV 头 + 最多 8 个媒体 tag**，确认音视频轨道标志正确后才把数据交给前端。它有字节上限和 tag 数上限，**但没有独立的墙钟超时**。

`[推断]` ZLM 有 GOP 缓存时这 8 个 tag 通常瞬间到齐，影响很小；**只有音频缺失、且流是冷启动时**，可能要等到第 8 个视频 tag（低帧率下就是几百 ms）。

`[事实]` 本次在你页面上点开一个节点后，`<video>` 元素创建出来了，但 **8 秒内 `videoWidth/Height` 一直是 0×0、`buffered.length` 一直是 0**（我点到的可能是分组节点而非真实通道，不能据此定罪）。

`[观点]` **这一项先别改，先加日志。** 记录 `correctFLVTrackFlags` 的开始/结束时间、读了多少字节、几个 tag、为什么结束（不要记源地址里的密码）。只有当它对首帧的贡献被量出来是几百毫秒以上，才值得动——动它要处理"超时后 reader 与转发同时读同一个 Body"的并发问题，风险不低。

**它解释不了稳态的 3 秒延迟**（那是 §二），只可能解释"点开慢"。

---

## 五、服务端和相机：这一轮只确认、不改

| 位置 | 现状（有代码证据） | 结论 |
|---|---|---|
| Nginx | `proxy_buffering off` / `proxy_request_buffering off` 都已设 | `[事实]` 不背锅，别动 |
| ZLM `AddPull` | `client.go:99-101` `enable_hls=1`、`enable_mp4=0`、`rtp_type=0`(TCP) | `[事实]` 前端走 FLV 不走 HLS，**HLS 是纯开销，不是延迟原因**；确认无 m3u8 消费者后可关，收益是 CPU/磁盘 |
| ZLM 全局配置 | 安装脚本只设端口和协议开关，`mergeWriteMS`/`gop_cache`/`lowLatency` 都用发行版默认 | `[待实测]` 需要在 Ubuntu 上用 `getServerConfig` 看**运行时**值，不要看文件 |
| WebRTC | `install-ubuntu.sh:198-203` 把 rtc 所有端口都设成 0 = 明确关闭 | `[观点]` 想上 WebRTC 是另一个工程，做完 §二 之前不建议动 |
| 相机 GOP | 仓库里看不到，只能到设备上看 | `[推断]` I 帧间隔若是 50/100 帧（2/4 秒），会决定**起播延迟下限**；建议测试机改成 = 帧率 |

拉运行时配置（在你 Ubuntu 上跑）：

```bash
SECRET=$(sudo cat /etc/webmims/live-server1/api.secret)
curl -s "http://127.0.0.1:18080/index/api/getServerConfig?secret=$SECRET" | python3 -m json.tool \
  | grep -E "mergeWriteMS|gop_cache|lowLatency|paced_sender|modify_stamp|directProxy"
```

---

## 六、按"成本/收益"排的执行顺序

| 顺序 | 动作 | 改哪 | 预期收益 | 风险 |
|---|---|---|---|---|
| 1 | **开 `liveBufferLatencyChasing` 三件套 + 删手写 3 秒追帧** | `components/video-player/.../video-wrap.vue` 4 行 | **峰值降 1.5~2s** | 追帧时轻微跳帧 |
| 2 | `fixAudioTimestampGap: false` | 同上 1 行 | 几十~几百 ms | 若真有音轨，需回归音画同步 |
| 3 | 量一次相机直连 RTSP 的延迟（§七） | 不改代码 | 决定 4 要不要做 | 无 |
| 4 | 测试相机 I 帧间隔改成 = 帧率 | 相机配置 | **可能 1~3s**（取决于 3 的结果） | 码率上升 |
| 5 | 给 `correctFLVTrackFlags` 加计时日志 | live-server1 | 只是取证 | 无 |
| 6 | 按 5 的数据决定要不要加探测超时 | live-server1 | 首帧几百 ms | 并发读取，需谨慎设计 |
| 7 | 关 `enable_hls` | `zlm/client.go:99` + 全局配置 | **不降延迟**，省 CPU/磁盘 | 确认无 m3u8 消费者 |

`[观点]` **1 和 2 一起做，做完先量。** 大概率 1 就把你最难受的那部分解决了。**一次只改一层**，否则量出来的数说明不了任何问题。

---

## 七、怎么证明有效（改之前先测基线）

手机开秒表摆相机前，同一路相机、同一子码流、同一台客户端，依次记读数：

```bash
# ① 相机直连（= 相机编码+GOP 贡献）
ffplay -fflags nobuffer -flags low_delay -rtsp_transport tcp -analyzeduration 0 -probesize 32 \
  "rtsp://user:pass@<相机IP>:554/..."

# ② ZLM 原生 FLV（和①的差 = ZLM 贡献）路径注意是 .live.flv
ffplay -fflags nobuffer -flags low_delay "http://127.0.0.1:18080/live/<流名>.live.flv"

# ③ Go 兼容出口（和②的差 = 兼容层贡献）路径是 .flv
ffplay -fflags nobuffer -flags low_delay "http://127.0.0.1:19001/live/<流名>.flv"

# ④ 浏览器 twoScreen 页面（和③的差 = 播放器贡献）← §二 就在这一段
```

浏览器侧不用秒表也能量到播放器那一段，F12 控制台跑：

```js
const v = document.querySelector('video')
setInterval(() => {
  const lag = v.buffered.length ? (v.buffered.end(v.buffered.length-1) - v.currentTime) : null
  console.log(new Date().toLocaleTimeString(), 'lag=', lag && lag.toFixed(2))
}, 1000)
```

**改前跑 10 分钟、改后跑 10 分钟。** 改前你应该看到 lag 在 0.5 → 3.x 之间锯齿；改后应该是 0.5 → 1.5。**这条曲线就是 §二 是否成立的直接判据。**
注意：`lag` 是浏览器积压，**不等于端到端延迟**——上游若已慢 2 秒，lag=0.5 时画面照样慢 2.5 秒。所以 ①②③ 的秒表基线不能省。

---

## 八、需要你确认的

1. 上面 ①~④ 四个基线读数各是多少？（这决定 §五、§六 的第 4 项要不要做）
2. 延迟是**恒定 3 秒多**，还是**在 0.5 和 3 秒之间来回跳**？——如果是后者，§二 基本定案。
3. 相机型号和当前 I 帧间隔？
4. 有没有别的系统在消费 HLS（m3u8）？决定第 7 项能不能做。

---

## 九、本文没做的事

未修改任何前端代码、Go 代码、ZLM 配置、相机参数、Ubuntu 服务。
未实测你当前问题流的端到端秒数——工作区够不到你的相机和 Ubuntu，浏览器侧我只确认了页面加载和组件引用链。
所有收益数字均为待实测，不是承诺。
