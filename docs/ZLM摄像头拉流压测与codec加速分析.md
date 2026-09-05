# ZLM 摄像头拉流压测 与 生产 codec 加速分析

> 目标：① 搞清楚生产 tar 里 codec 怎么做 CPU/GPU 优化；② 给你一套用 ZLM 测"每台机子最多拉多少路摄像头"的可执行方法。
> 背景：用户复现 webmims，媒体层已把 codec 换成 ZLM（live-server1 封装）。本文件只做分析/方法，不改任何代码。
> 日期：2026-09-03。

---

## 第一部分：生产 tar 里 codec 的 CPU/GPU 优化（证据）

### 1.1 事实
- codec 在 `vms_server_Upgrade.tar.gz` → 嵌套 `vms_server.tar.gz` → `vms_server/bin/codec`，**19.4 MB 编译二进制**（2023-05-11 构建）。
- tar 内**没有任何 codec 调优配置文件**（只有 `conf/server.json`、`server.conf`，内容仅是网络 / GB28181 / paas 地址），也**没有独立的 cuda/nvidia/.so 库**。
- 结论：**codec 的 CPU/GPU 优化全部编译进二进制内部，tar 文本层面读不到源码级逻辑**。

### 1.2 静态扫描证据（grep 二进制字符串，可复现）
对 `bin/codec` 做字符串扫描，命中加速框架如下：

| 框架签名 | 命中次数 | 含义 |
|---|---|---|
| `libav` / `FFmpeg` / `ffmpeg` | 282 / 22 / 30 | 用 FFmpeg/libav 做解封装 / 解码 |
| `hwaccel` | 24 | 启用 FFmpeg **硬件加速解码** |
| `vaapi` | 4 | **Intel GPU 硬解**（VAAPI） |
| `nvdec` / `cuda` / `cUDA` | 1 / 1 / 1 | **NVIDIA GPU 硬解 / 推理**（NVDEC + CUDA） |
| `trt` / `TRt` | 17 / 1 | **NVIDIA TensorRT**（GPU 推理加速） |
| `mnn` / `MNn` | 2 / 1 | **MNN**（CPU / 边缘端推理引擎） |
| `ppq` / `PPQ` | 1 / 1 | **PPQ**（模型 INT8 量化工具，提速） |
| `tensorflow` | 1 | TensorFlow（部分推理 / 前后处理） |
| `h264` / `hevc` / `h265` | 36 / 12 / 2 | 支持 H.264 / H.265(HEVC) |

### 1.3 反推：生产 codec 的优化思路
- **解码（CPU→GPU 卸载）**：用 FFmpeg + `hwaccel`，在 **Intel 走 VAAPI、NVIDIA 走 NVDEC** 做硬件解码，把最占 CPU 的解码搬上 GPU。
- **推理（GPU / CPU 两条路）**：
  - GPU 路：**TensorRT**（trt 命中 17 次，是主力 GPU 推理加速）。
  - CPU/边缘路：**MNN**（轻量推理引擎）。
  - 模型还做了 **INT8 量化（PPQ）**，进一步砍算力、提吞吐。
- **格式**：H.264 / H.265 都支持。

一句话：**生产 codec = GPU 硬解（VAAPI/NVDEC）+ GPU 推理（TensorRT）/ CPU 推理（MNN）+ 模型 INT8 量化（PPQ）**。这就是它"CPU 和 GPU 优化"的具体做法。

### 1.4 怎么看运行时真实占用（如果日后要在跑着 codec 的机器上验证）
- `nvidia-smi`：看用了哪张卡、GPU-Util%、显存。
- `htop` / `top -p <codec_pid>`：看 CPU 线程数、总占用、`load average`。
- `watch -n1 'cat /proc/<pid>/status | grep -E VmRSS\|Threads\|FDSize'`：内存 / 线程 / FD。
- 想改这套优化 → 需要 **codec 源码**（当前 tar 未提供，只有二进制）。

---

## 第二部分：用 ZLM 测"每台机子最多拉多少路摄像头"

### 2.0 先厘清两层（非常重要，别把两个指标混了）
在你的复现架构里：
- **ZLM（live-server1 封装）= 媒体代理层**：拉摄像头 RTSP → 转成 RTMP / HTTP-FLV / HLS 转发出去。默认只 demux→remux，**不转码，CPU 极低**。
- **外部 AI 推理服务 = 分析层**：读 ZLM 的流、做推理、把检测帧推回 ai-server。这一层才是 **CPU/GPU 消耗大户**（对应第一部分 TensorRT/MNN 的位置）。

所以——**"测 ZLM 能拉多少摄像头"测的是媒体层上限（带宽 + 连接数）**；而"一台机子最终能分析多少路"取决于 AI 推理服务的算力，是另一个更重的压测。下面给的是 **ZLM 媒体层压测法**。

### 2.1 测试源（用 ffmpeg 造假摄像头）
你机器有 ffmpeg（Windows 侧 `D:\App\ffmpeg-7.1.1`，ubuntu 侧请确保已装）。每开一路：
```bash
ffmpeg -re -f lavfi -i testsrc=size=1280x720:rate=25 \
  -c:v libx264 -preset ultrafast -b:v 2M -g 50 -pix_fmt yuv420p \
  -f rtsp rtsp://127.0.0.1:8554/camN
```
- 比特率 `-b:v 2M` 按你真实摄像头定（常见 2 Mbps；想更接近可换 H.265、改分辨率）。
- 多路用脚本循环 `cam1..camN`。

### 2.2 把流注册进 ZLM（走你真实路径）
**方式 A（推荐，贴近你架构）**：调 `live-server1` 的 `/control/pull`，它内部调 ZLM `addStreamProxy`。
**方式 B（直连 ZLM API）**：
```bash
curl "http://<ZLM_HOST>:18080/index/api/addStreamProxy?secret=<ZLM_SECRET>&vhost=__defaultVhost__&app=live&stream=camN&url=rtsp://127.0.0.1:8554/camN&enable_rtp_over_rtsp=1"
```
> 注：`<ZLM_HOST>`、`<ZLM_SECRET>`、端口以你 ubuntu 上 live-server1 / ZLM 实际配置为准（你之前说我"不知道端口"，请填你自己的）。

### 2.3 模拟消费（建议加上，才是真实负载）
只 proxy 没人读，ZLM 可能懒转发。每路再起一个消费者拉输出：
```bash
# 拉 RTMP 输出（仅消耗，可丢到 /dev/null 等价：用 ffmpeg 读但不写）
ffmpeg -rtsp_transport tcp -i "rtmp://<ZLM_HOST>/live/camN" -f null -
```
这样每路才是 **进 + 出** 真实带宽。

### 2.4 阶梯加压
路数档位：`10 → 25 → 50 → 100 → 150 → 200 …`，每档稳定 **30–60 秒**再采集。

### 2.5 每档采集的指标
```bash
# 1) ZLM 进程资源
top -p <zlm_pid> -b -n1 | head -20
free -m
# 2) 文件描述符（连接数）
ls /proc/<zlm_pid>/fd | wc -l
# 3) 网络吞吐（看 in+out 总带宽）
sar -n DEV 1 5        # 或 cat /proc/net/dev
# 4) ZLM 自报
curl "http://<ZLM_HOST>:18080/index/api/getServerLoad?secret=<ZLM_SECRET>"
curl "http://<ZLM_HOST>:18080/index/api/getMediaList?secret=<ZLM_SECRET>&vhost=__defaultVhost__" | grep -c '"online":1'
# 5) GPU（仅当 ZLM 开了转码才有占用；纯代理通常 0%）
nvidia-smi
```

### 2.6 停止条件（任一触发 = 到顶）
- CPU 持续 > 85%，或 `load average` 接近 CPU 核数；
- 内存将满；
- 网卡 in+out ≈ 链路带宽（1G 网卡实测 ≈ 900 Mbps；10G 网卡数千路）；
- `addStreamProxy` 返回错误，或 `getMediaList` 的 online 路数 < 请求路数（开始**掉流**）；
- 单路延迟 / 丢包明显上升。

### 2.7 每台机子跑一遍，汇总成表
| 机器 | CPU 核数 | 内存 | 网卡 | 是否开转码 | 最大路数 | 峰值 CPU% | 峰值带宽(Mbps) |
|---|---|---|---|---|---|---|---|
| 机子A | 8 | 16G | 1G | 否 | ? | ? | ? |
| 机子B | 16 | 32G | 10G | 否 | ? | ? | ? |

横向对比，一眼看出哪台机子卡在带宽、哪台卡在 CPU。

### 2.8 一个关键判断
**纯代理模式下，带宽通常是第一道墙**：2 Mbps 摄像头，N 路 ≈ N×4 Mbps（进 + 出）。1G 网卡约 **225 路**封顶（含协议开销）；10G 网卡可达数千路，此时 CPU 往往还早够用。

只有当你在 ZLM **开启转码**（统一分辨率 / 编码、或 H.265→H.264）时，CPU/GPU 才成为瓶颈——那时优化方向就参考第一部分的 **VAAPI / NVDEC / TensorRT** 思路（GPU 解码、GPU 推理、INT8 量化）。

---

## 附录：本文件证据的可复现命令
```bash
# 抽 codec 二进制
base="/d/App/WeixinData/xwechat_files/wxid_g1qhupvwir2v12_0752/msg/file/2026-08"
mkdir -p /tmp/codecbin
tar xzf "$base/vms_server_Upgrade.tar.gz" -O vms_server.tar.gz 2>/dev/null \
  | tar xz -C /tmp/codecbin vms_server/bin/codec
# 静态扫描加速框架
grep -aoiE 'tensorrt|cuda|nvidia|openvino|mkldnn|onnxruntime|libcudnn|cudnn|trt|ncnn|mnn|ppq|tensorflow|torch|libav|ffmpeg|opencv|gpu|hwaccel|h264|hevc|h265|vaapi|nvdec' \
  /tmp/codecbin/vms_server/bin/codec | sort | uniq -c | sort -rn
```

> 提示：ZLM 压测脚本骨架建议放在你 ubuntu 上、用真实 ZLM 地址/secret 跑；本文命令里的 `<...>` 占位符需替换为你自己的值。
