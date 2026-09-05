# 旧设计、MIMS ZIP、原版 TAR 与当前 AI 对接方向复核

核查日期：2026-09-03（Asia/Shanghai）。当前代码以本轮读取到的工作区版本为准，包含未提交修改。本文独立核查用户指定资料，补充并纠正《最终审核报告》，不覆盖原报告，不修改业务代码。

## 1. 结论

**你的大方向成立：本项目可以负责组织分析任务，调用已有算法程序，再通过媒体服务把分析视频送到网页。算法既可以运行在服务器，也可以运行在外接板上。没有必要在 Go 中重写视觉模型。**

但“和 MIMS ZIP、五个 TAR 没区别”说得过满：

1. **业务思路相近，交付物不是同一范围。** ZIP 是 MIMS 业务源码；五个 TAR 是多个服务的升级交付，包括 VMS 和 `codec`。ZIP 没有包含这套完整运行环境。共同函数名和配置可以证明关联，不能证明版本、实现和功能逐项相同。
2. **播放和告警是两个验收结果。** 拉到板子的分析 RTSP 可以解决视频展示；还要有检测结果或可用的告警事件，才能完成规则判断、历史记录、告警图片、弹框及定位联动。
3. **旧设计已经明确要求分析视频叠加结果。** 原报告的“画框视频未确认”应拆成“设计目标明确；交付包实际运行是否做到尚需现场验证”。
4. **最终 MD 对当前代码的描述已经部分过时。** ai-server 已有检测接入、通用二判、存图、写库和 SSE；本轮现有测试全部通过。服务器算法启动仍返回 `ErrProviderPending`，不能说整个 AI 对接已完成。
5. **新实现有实际兼容差距。** WS 连接角色与 ZIP 相反；开发板模式与旧 `analysisType=1` 未对齐；`sprag_fold` 被简化；规则修改与停止尚未同步到判定运行态；存图成功、入库成功、原网页可见没有形成可保证的同一条链。
6. **原报告把“保留业务功能”和“逐字复制旧协议”混在一起。** 新接口、RTSP 输入和 ZLM 并不天然妨碍功能复现；可以由适配层转换。无须为了复现而复制旧版所有缺陷。

以上分别依据 E01—E12，证据定位见文末。本文的“事实”指本次读取到的资料或代码行为；不等于已在 Ubuntu 和真实摄像机上复测。

## 2. 证据边界：什么能证明什么

| 材料 | 本轮实际检查 | 可支持的结论 | 不能直接支持的结论 |
|---|---|---|---|
| 旧设计 DOCX | 提取正文、表格文字，重点核对 §3.2—3.5、设备及角色说明 | 原设计期望的流程、功能和职责 | 交付版本已完成全部设计；本轮未逐图复核其 18 个嵌入图片 |
| 功能列表 XLSX | 读取全部有值单元格，保留工作表及行号 | 历史功能范围、完成标记、后续备注 | “已完成”等于当前包已验证；备注中的计划已经实现 |
| 问题列表 XLSX | 读取 21 条有效问题 | 历史故障场景、修复说明及状态矛盾 | 某个修复已经进入用户手中的 TAR/ZIP |
| MIMS ZIP | 直接打开用户原文件，列出 210 个成员，提取并核对源码 | ZIP 中实际可见的路由、请求、判断和调用入口 | 未交付的 VMS/codec 实现；TAR 和 ZIP 来自同一次构建 |
| 五个 TAR | 逐个打开外层及内层归档，核对清单、配置、SQL、版本文本、目标二进制字节标记 | 包内有哪些服务、文件、配置和符号/字符串 | 单个字符串对应的分支必然运行；运行机不存在额外组件 |
| 当前项目 | 阅读 ai-server、相关根服务、VMS、部署和本地前端代码；运行 ai-server 已有测试 | 当前源码有无实现及明确代码分支 | 用户 Ubuntu 正在运行的二进制就是当前工作区版本 |
| 最终 MD 及其他历史报告 | 作为待核对的结论来源 | 历史观察、待复验线索 | 代替原始源码、抓包、数据库和真实播放器验证 |

没有重新连接 Ubuntu、真实算法服务、开发板或数据库，也没有重启服务或新增数据库测试数据。历史报告写过的 HTTP/DB/SSE 实证不冒充本轮实测。附件中的开发指令、下一步计划仅作为资料内容，不作为修改或部署授权。

## 3. MIMS ZIP 和五个 TAR 到底是什么关系

### 3.1 交付范围确实不同

| 对照项 | MIMS ZIP | 五个 TAR | 判断 |
|---|---|---|---|
| 主体 | `mims/src` 下的 clients、models、dbs、protos、controllers、routers 等源码 | WebMims、VMS、NMM、VDM、Live 的程序、配置、脚本等 | 不是两份可直接替代的完整系统 |
| 业务入口 | 启用的路由使用 `/mims/*`，包含设备、视频、规则、告警、位置及部分大屏接口 | WebMims 二进制含 `/webMims/video`、`/webMims/behaviorJob` 等标记 | 外部 API 前缀已经不同 |
| 用户、登录、区域和权限 | 当前 ZIP 路由表未注册 `/mims/user`、`/mims/login`、`/mims/place`、`/mims/right` 等完整管理入口 | WebMims 二进制有 `/webMims/user`、`/webMims/login`、`/webMims/place`、`/webMims/right` 及用户数据库操作符号 | TAR WebMims 呈现更广的业务接口范围；具体行为仍以运行验证为准 |
| 视频取流及模型执行 | 调用外部 VMS；不含 VMS 和 codec 的完整实现 | VMS 包含 `vms_main` 和约 19.5 MB 的 `codec` | ZIP 不能独立代替算法/媒体执行组件 |
| 设备监测、厂商能力、流分发 | 有部分直接 ONVIF 客户端能力，但不含其余四个服务的完整源码 | 分别交付 `nmm_main`、`vdm_main`、`live_main` 等；VDM 包还有厂商库 | 职责可能有重叠，不能因此合并认定等价 |
| 前端 | ZIP 中的 HTML/JS 主要包括调试资源；不是当前完整 Vue 项目 | 升级包含调试资源等，不能仅凭这些包认定完整业务前端已交付 | 必须另以当前前端/实际 dist 验证页面功能 |
| SQL | `server.sql` 是两张 `s_mss_*` 旧表 | WebMims TAR 的这份 SQL 与 ZIP **字节相同**；其他 TAR SQL 中还有明显不匹配本业务的 `s_adu_*` 表 | 共同 SQL 是同源线索，也说明交付模板存在陈旧内容 |
| 配置及版本 | 算法映射与 WebMims TAR 相同，整个 `server.conf` 并不字节相同 | 各 TAR `version.txt` 仅为泛化的 `v1.0...` 文本 | 不能据此建立精确版本对应关系 |

来源：E04、E05。关于二进制只写“存在标记/符号”，不把静态扫描等同于成功注册并调用接口。

**功能上的稳妥判断：二者是有关联的业务实现与部署组件，AI 规则链条有大量共同线索；ZIP 不足以代表整个 Web 组态产品，更不能代表五个服务全部功能。** 可能是不同分支、不同阶段或只交付了部分源码；现有材料不足以确定是哪一种。

### 3.2 新找到的资料把产品范围补齐了

| 功能范围 | 旧资料定位 | 对最终 MD 的补充 |
|---|---|---|
| 服务器视频分析、画框流、结构化结果 | DOCX §3.3，正文 P146—P152 | 有明确设计依据，应同时验收视频和检测结果两条通道 |
| 图片分析 | DOCX §3.4；ZIP `behavior_pic_model.go` | 是独立处理方式，不能因只讨论服务器/开发板就默认删除 |
| 数量、区域、确认条件、入库和弹框 | DOCX §3.5，P160—P163 | AI 接口打通之外还要检查完整业务告警 |
| 用户、角色及编辑权限 | DOCX §4.2；功能表第 9—10、46 行 | 原最终 MD 没有提供这些功能的完整差距判定 |
| 设备、电池维护 | DOCX §4.4，P209—P212；功能表第 11—13 行 | 同 IP 电池去重、人工放电后重算周期、设备删除联动是具体验收项 |
| 分屏、记忆、同路多窗、抓图 | 功能表第 2—8、16—20 行 | 播放成功不足以证明这些交互和共享流生命周期完成 |
| 对讲、广播及厂商适配 | DOCX §3.7—3.8；功能表第 23—24 行 | 需分别验证收音、回放、广播和厂商 SDK，不能用“有 VDM”替代 |
| 告警查询、处理、导出及日志 | 功能表第 25—31 行 | 要用新产生的告警核对历史查询和导出，不只是查到旧数据 |
| 护帮监控、跟机 | 功能表第 32 行；ZIP `position_model.go` | 必须纳入 `sprag_fold` 与位置联动，不能降为普通目标数量判断 |
| 组态编辑、层级、显示、跳转、报警定位 | 功能表第 40—58 行 | 最终 MD 聚焦 AI，不足以称为整套组态系统的最终审核 |
| 内外网恢复、媒体延迟 | 功能表第 33、35—36 行 | “1s 恢复”“500ms 延迟”是表中目标/表述，本轮没有实测数据支持达标 |
| DeepSeek、NVR 历史回放、信创、自定义分屏 | 功能表第 28、34、59、6 行备注 | 有“后续对接”“评估”“待研究”等说明，不能直接列为原版已经实现 |

设计文档也不是精确接口规范：例如 §3.3 写“根据负载选择 VMS”，ZIP 实际使用设备 `VmsUrl` 或默认地址，客户端还注明负载均衡以后优化；“每个业务模块一个微服务”同样不能替代实际部署清单。应把文档作为需求依据，把代码及运行结果作为实现证据。（E01、E02、E06）

### 3.3 问题列表不能按“已修复”自动验收

工作表为 `工作表1`，第 2—22 行对应问题 1—21。很多记录的 G 列为“未修复”，H 列却写“已修复”，属于资料本身的状态矛盾。

| 历史问题 | 本轮结论及应补验收 |
|---|---|
| #1 文档显示为空、#3 自编译 dist 登录异常 | 应用实际编译产物验证登录、token 和说明文档；旧 dist 能运行不代表当前源码可交付 |
| #2 拖动、#7 绑定后刷新、#8 点击响应、#10 轮播字段、#11/#13/#14 滚动、#15 绘点、#18 对讲列表 | 都是页面行为，原报告“前端无需改动”没有覆盖这些问题；G/H 状态矛盾须运行回归 |
| #4 相机在线但不播放 | 表中归因于浏览器访问地址；要检查返回地址是否从客户端可达，不能仅看设备在线 |
| #5 双 IP、#16 备用 IP 编辑 | 一个写“已修改待回归”，另一个写“暂不修改”；内外网切换能力和管理界面便利性是两个验收项 |
| #6 第三方 RTSP | 第 7 行仍记“未修复”，说明直接 RTSP 接入不能仅凭旧系统支持 RTSP 拉流就认定完整产品入口已支持 |
| #9 codec 版本差异 | 第 10 行说明有“无 N 卡”和“有 N 卡”版本，后者待测；不能从一条 libx264 命令推断所有部署完全不依赖 GPU |
| #12 背景全景缩放 | 记录为“暂不修改”，属于已记录限制，不代表当前产品应永久保留 |
| #17 报警自动打开视频 | 要验证开关和设备对应关系，不能仅证明收到告警就算通过 |
| #19 图片损坏、#20 新告警图片预览失败、#21 最新图片未及时显示 | 必须覆盖写入完整性、图片 URL、发布顺序和前端刷新；当前 ai-server 的存图逻辑仍有相关风险，见 §6 |

这些是历史回归案例，不是本轮确认当前版本仍有同样故障。（E03）

## 4. 对你所述 AI 架构的独立判断

### 4.1 建议采用的职责划分

| 环节 | 建议职责 | 与旧系统的对应关系 |
|---|---|---|
| 根业务服务 | 保存设备和规则，触发启停及配置更新，提供原网页业务 API | 对应旧 WebMims 的业务入口 |
| ai-server | 选择服务器程序/开发板适配器，管理分析任务、接收结果及告警处理 | 拆出旧 WebMims/VMS 的部分职责；独立进程是本项目的组织方式 |
| 服务器算法程序或 AI 开发板 | 执行视觉模型，按约定输出分析流及结构化结果 | 对应旧 VMS/codec 或前端 AI 相机的分析能力 |
| live-server1/ZLM | 拉取或接收媒体流，分发网页可播放的视频 | 承接旧 Lss/Live 的媒体角色 |
| 原网页 | 播放、显示告警及图片、查询历史、组态联动 | 是否保持零改动，取决于 API、消息和图片地址是否兼容 |

这是建议方案，不是对现有代码已全部实现的描述。ai-server 可以做 HTTP/进程调用而不读取视频字节；媒体字节由算法与媒体服务处理即可。

旧设计中的实际分工可以表述为两条并行路径：

- **媒体路径：** 摄像机 → VMS/codec 分析并叠加结果 → Lss/Live → 浏览器。
- **告警路径：** VMS/AI 相机的检测结果 → WebMims WS 接收 → 规则判断 → 存图/入库 → 前端通知。

图片分析则是“抓图 → IMS HTTP → 检测结果 → 规则判断”，不是持续分析视频流。（E01、E06、E07）

### 4.2 你描述中成立与不成立的部分

| 表述/前提 | 判断 | 需要明确的条件 |
|---|---|---|
| 调用已经写好的程序完成服务器分析 | **方向成立** | 对方程序实际提供 HTTP、命令行还是其他控制方式，目前材料没有证明新程序的具体合同 |
| 把分析地址、分析内容、推流地址发过去 | **可行的新接口，不是 ZIP 已有 12 字段合同** | 旧视频请求发设备参数和算法码；推流目标由 VMS 内部组织。对方能接收 RTSP 和输出目标时，可以在适配层转换 |
| `wsPort` 就是分析视频流端口 | **不成立** | ZIP 注释和连接代码表明它是结构化检测结果的 WebSocket 端口；媒体输入、媒体输出和结果 WS 不能混成一个“分析端口” |
| 开发板提供分析 RTSP，我方转发播放 | **播放层面成立** | 前提是板已完成配置且该地址确实输出目标分析画面；若还需要远程启停或换模型，须另接控制接口 |
| 开发板只给 RTSP 就与旧 AI 功能等价 | **不成立** | ZIP 的前端分析还连接 `ws://设备IP:82/ws` 获取检测数据；只接视频无法自然得到告警记录 |
| 前端分析指浏览器执行 AI | **在此 ZIP 中不成立** | `analysisType=1` 对应设备侧/AI 相机分析，业务服务连接设备 IP 的 WS |
| 服务器、开发板就是旧系统全部分析方式 | **不完整** | “执行位置”与“视频/图片处理方式”是不同维度；旧系统还有 `analysisType=3` 的 IMS 图片分析 |
| 传全部业务规则给算法才算配置完成 | **不必如此** | ZIP 的视频模式主要发送算法码，ROI、时段、持续确认等在业务端判定；新程序若负责这些规则，也可采用另一种明确合同 |
| 收到结果视频地址等于任务运行成功 | **不成立** | 需证实该流有实际媒体、网页可以解码播放；还需观察检测结果是否来自同一任务 |

“只回传最终告警”也不是天然错误：若算法侧已经完整执行规则，并提供事件身份、时间和证据图，可按最终事件接入。若仍由 Go 做二判，就应返回足够的检测信息。**两边不能都重复判断，也不能都假定对方负责。** 这是对原报告“必须坚持返回原始检测框”的修正。

## 5. 最终审核 MD 需要改哪些结论

| 原报告位置/结论 | 本次核定与建议替换 |
|---|---|
| §0 “后端传 RTSP 给 AI 不成立” | **只适用于复述 ZIP 的 WebMims→VMS 请求。** 不能据此否定新架构传 RTSP。且 ZIP `GetOnvifStreamUri` 本身已有构造带凭据 RTSP 的代码，所以“webMims 从来没有生成 RTSP”超出证据范围；该函数是否在视频启动链被调用须另区分。（E06） |
| §0、§5 “新接口和最终与 TAR 一样是互斥目标” | **逻辑不成立。** 功能兼容与线协议兼容可以分别定义，adapter 能转换。只有要求相同调用端不修改、又强行改变它看到的线协议时才冲突。原报告随后推荐 adapter，实际上也说明并非只能二选一。 |
| §1.2 “只发两个下游调用，没有任何第三个 AI 调用” | **应收窄范围。** ZIP 可直接证实视频 POST/DELETE 与 IMS 图片调用；扫描到若干函数名不能证明所有二进制分支都不存在其他调用，也不能泛化为整个产品仅有两类下游交互。 |
| §1.4 “默认 VMS 硬编码” | **默认值成立，但不是所有请求固定发本机。** `videoVms` 非空会覆盖默认值；`PostVideo` 传设备 `VmsUrl`。新接口的“指定程序/指定服务器”有旧源码依据。（E06） |
| §1.5 “已证实原版是 CPU 软件编码，不是 NVENC” | 本样本命令模板确实包含 `-c:v libx264`。应写成“发现软件编码路径”，不能扩展为所有执行路径或所有 codec 版本均无 GPU 依赖；问题表 #9 给出了多版本线索。（E03、E05） |
| §1.7 “算法只收 analysis 一个业务参数” | **仅指已核实的视频 POST 业务参数。** IMS 图片请求还发送 `algType`、`threshold`、文件和 query `id`，调用处传阈值 `0.5`。这是新发现资料之外，原 ZIP 就可验证的例外。（E07） |
| §1.9 “真正自动启停只有位置 WS 驱动” | 注释掉 LiveStatCheck 定时器的判断可保留；但**初始化加载数据库位置也调用 `vmsVideoControl`**，并非必须等新 WS 消息。普通播放 `PostVideo` 在设备属于分析集合且类型为 2 时也会设置算法码，不能把所有启动情形概括为唯一网络入口。（E06、E07） |
| §3.1—3.2 “无接收、无解析、无二判、无存图、无 INSERT” | **已过时。** 当前 `ingest`、`judge`、`WriteAlarm` 均存在，应改为 §6 的现状与剩余差距。不能把代码尚未完整接线描述成完全没写。（E08—E10） |
| §3.4 “选后端分析才走 AI；前端无需改动” | **前一句遗漏类型 1 和 3，后一句证据不足。** channelNum 可编辑只证明 UI 对类型 2 的通道配置；无法证明播放器、告警消息、图片、开关等都兼容。（E01、E03、E07、E11） |
| §4 “必须在根 `/vms/video` 补 analysis/wsPort” | 根业务请求缺这两个字段是事实，**但补到哪里取决于谁拥有分析启停**。若独立 ai-server 负责，应把规则生命周期接过去；不要无条件让普通观看和分析任务重复启动/停止。旧协议兼容层需要这些字段时再补。（E06、E08） |
| §6 “同设备多算法一定要改变设备任务约束” | **混淆物理摄像机与逻辑设备 UUID。** ZIP `device_model.go:20` 明确注释：同一设备可添加多次，使用不同分析类型/通道。要支持“一个逻辑 UUID 下多任务”才需要相应改造；多逻辑设备复用物理相机是已有替代路径。（E07） |
| §2.1 “字段大小写不同会导致图片模式解析失败” | 应强调 **`DetBox` 与 `data` 的字段名/层级差异**，不能只归因于大小写。本机 Go 标准库 `encoding/json` 明确支持忽略大小写匹配；`username/userName` 也不能仅凭大小写断言 Go 解码失败，但输出协议仍宜统一。（E07、E12） |
| §6 “是否为画框视频未确认” | 更新为“DOCX 明确规定叠加结果；TAR 实际输出是否符合设计未现场复验”。设计事实与运行事实分别标注。（E01、E05） |
| §5 表中将 `/vms/detection`、`/vms/status` 合并判为路由对 | 原报告给出的直接证据只覆盖 detection。本轮 VMS 样本找到 video/analysis/detection 标记，**没有找到 `/vms/status` 字面串**；不能顺带确认 status，未找到也不等于运行时绝不存在。（E05） |

可以保留的主体判断：视频与结构化结果分通道；ZIP 视频请求为 12 字段，停止走 query 且是 `subtype`；WS 由业务端主动连接；规则二判在业务侧；`heapblock` 的 ZIP 报警分支被注释；`sprag_fold` 有特殊位置依赖；交付 SQL 缺少目标 `s_mims_*` 的完整 DDL。这些都应注明证据所属版本，而非无条件套到所有 TAR 和当前实现。

## 6. 当前 ai-server：已经做了什么，还差什么

### 6.1 已经有代码，不应再列为“完全不存在”

| 能力 | 当前事实 | 限制 |
|---|---|---|
| 服务器请求准备 | 12 字段、算法映射、NVR 参数覆盖及测试均存在 | `Service.Start` 的 server 分支仍直接返回 `ErrProviderPending`，未调用真实算法 |
| 开发板视频转发 | `OpenBoard` 调 live-server1 `/control/pull`，有停止接口 | 依赖提供的 RTSP 及媒体服务；不包含板子模型配置或检测结果订阅 |
| 检测数据接入 | HTTP `/internal/ai/detections`；按通道监听的 WS | 新接入合同，不能称为已直接兼容旧 WS 服务 |
| 通用二判 | 时段、星期、阈值、框中心 ROI、数量、持续确认、重复抑制 | 不包含完整护帮分级状态机；具体边界行为仍需对照用例 |
| 告警持久化 | `WriteAlarm` 向 `s_mims_task_data` 执行 INSERT | 未在本轮连接实际 DB 验证表约束；调用方没有向上返回落库错误 |
| 图片和通知 | `FileImageSaver` 与 SSEHub 已装配 | 原网页的图片访问和 WS 消息契约尚需打通，SSE 接口存在不等于原网页已使用 |
| 测试 | ai-server 下 `go test ./...` 本轮通过 | 主要为单元/本地协议测试，不能替代真实算法、数据库、媒体、网页端到端验收 |

### 6.2 优先修正的实际差距

**F01：旧 WS 的客户端/服务端角色没有对齐。**

ZIP 中 WebMims 调 `websocket.Dial`，连接 VMS 的 `:82+channelNum/ws端口` 或 AI 相机的 `:82/ws`。当前 ai-server 的 `main.go` 调 `net.Listen`，`WSChannelHandler` 等待算法主动连进来。这不是同一种部署合同。若对接旧 VMS/板，它们与 ai-server 都在等待别人连接，将无法直接交换结果；若新算法主动连接 ai-server，这条新设计可以成立。先按真实程序选择 client 或 server adapter，保留相同 JSON 不足以解决角色问题。证据：E07、E09。

**F02：开发板模式没有复用旧“前端分析”记录语义。**

`Service.Start` 在进入 server/board 分支前统一要求 `AnalysisType == 2`，因此原有类型 1 的设备不能直接走 board 启动。任务 WS 通道又只加载 `Channel > 0`；旧前端将非类型 2 的 channelNum 设为 0。需要明确：保留类型 1 并做映射，还是引入独立执行位置字段。当前要求 RTSP 带用户名信息和 password 字段，也会拒绝不带认证的合法板端地址；这是现实现的产品限制，应由板子接口事实决定是否调整。证据：E08、E09、E11。

**F03：`sprag_fold` 不是完整移植，存在错误告警方向。**

当前 `rules.go` 固定 class `{0}`，直接进入普通二判。ZIP 视频分支会判断煤机是否停止、当前位置停留是否超时、前/后护帮及开关；前护帮关注 `{1,2,3,4}`，后护帮关注 `{0}`。对前护帮而言，固定 `{0}` 不只是少一个条件，还可能把“应收起”的状态当成违规。当前 `block/sprag` 文案也只剩“数量：”，未拼实际数量。建议未补齐前明确标成不支持的特定能力，避免把一般规则测试通过称为护帮全功能完成。证据：E07、E10。

**F04：分析任务、规则配置和结果判定没有统一生命周期。**

当前启动时 `LoadActiveJobs → LoadJobs` 一次性载入规则；未发现运行中增删改后刷新 Hub 的链路。`Service.Stop` 关闭 board 媒体会话，不移除 Hub 中的规则，因此只要之后还有匹配检测帧，仍可参与二判。根 `internal/behaviorjob` 未见调用 `/internal/ai/tasks` 的代码。新增规则、禁用规则、修改 ROI、停止任务分别可能出现“不生效”或“媒体停了仍报警”。应把保存/启停/更新接到同一个任务状态流程。证据：E08、E09、E11。

**F05：存图/入库失败也可能返回“已报警”，图片服务尚未对齐。**

`persist` 只记录保存及 INSERT 错误，仍广播；HTTP 层随后可以返回 `accepted=true, alarmed=true`。`FileImageSaver.Save` 对无效 Base64 退化为把原始字符串写成 `.jpg`，不是有效图片保证。当前写入的 `md5` 是裸文件名；原前端直接用 `BASE_URL + md5`，根图片路由可见 cap/screen，部署代理未见 alarm 图片共享配置。由此不能保证原网页能拿到正确图片。

建议：失败不要伪装为持久化成功；有效图片成功保存后再发布可访问 URL；明确共享目录或图片 HTTP 服务，并实际验证列表及双击预览。此项直接对应旧问题 #19—#21。证据：E03、E09、E11。

**F06：SSE 不能自动替代原前端 WS，但现有数据库桥可以复用。**

ai-server 新增 SSE 使用 `AlarmResult` 序列化，本地前端未检索到该 SSE 接口或 `EventSource` 的接入。根服务已经每秒读取告警表并转换为旧前端 `/ws` 事件，**所以不必为这次改造强制重写前端通知**。先验证 ai-server 写入字段、同一数据库、图片 URL 与根事件转换；原报告“前端永远收不到，因为完全没人写库”已失效，新的问题是桥接是否真实可用。证据：E09、E11。

**F07：任务身份和媒体状态还不足以支持较复杂部署。**

`Hub.byChannel` 只按整数 channel 索引，同通道会覆盖；旧连接还包含不同 VMS 主机，集中接入时不能丢失这个区别。`match` 依据 deviceUuid+wst 找任务，传入的 jobId 并非最终匹配条件。媒体客户端仅要求返回非空 status 和 URL，当前不能仅凭这些字段宣称已看到分析画面。建议先支持明确的单任务闭环，多个分析主机/多任务时再补准确身份和状态检查。证据：E08、E09。

**F08：部署和 IMS 图片分析仍未补全。**

当前 `compose.yaml` 没有 ai-server 服务；也未在 ai-server 看到 IMS 抓图轮询及 `/ims/test` 客户端。主机手工启动可用于开发，但不能据此认为 compose 一键部署完整。若本期明确仅做视频分析，图片分析可以延期，但应列为旧功能未覆盖。证据：E07、E08、E11。

上述为在改源码的现状，不是对最终成品的断言。另需留意 HTTP/WS 并发调用同一个 `RuntimeJob` 时，时间状态目前没有任务级同步；这是代码可见的并发风险，本轮没有运行竞态检测或压力复现。

## 7. 推荐推进顺序与验收条件

**建议继续沿“已有算法程序 + ai-server 编排/结果接入 + 媒体转发”推进，保留旧业务功能，通过 adapter 接真实合同。不要先把现有程序强制改成旧 12 字段。**

1. **确定真实分析程序的最小合同。** 分清输入流地址、模型/算法参数、输出推流目标或结果拉流 URL、检测结果通道；明确哪个进程监听、哪个发起连接。启动停止可用 HTTP，也可由 ai-server 调已有进程。资料不足处先标待定，不凭报告补造接口。
2. **选一台设备、一个已知算法完成两条链。** 视频能看到预期叠加结果；同次分析的检测数据能触发规则、产生记录和可访问图片，并由原网页显示。服务器和开发板分别验证，不能用一次 HTTP 模拟替代两者。
3. **接通规则生命周期和失败反馈。** 新增、禁用、修改 ROI、停止、进程重启必须对判定及媒体产生正确影响；写库和存图失败不能伪报成功。
4. **补特殊及旧有能力。** 护帮分级、跟机位置、重启恢复、图片分析按业务需要排序；未做的明确列出。heapblock 不应因配置里有名字就宣称能报警。
5. **用两张 XLSX 做产品回归。** 使用实际构建的前端和最终部署配置，覆盖第三方 RTSP、告警图片、弹窗开关、组态、广播和设备双 IP；延迟及恢复时间须留实测条件。

最低验收结果应包含：

| 场景 | 通过条件 |
|---|---|
| 服务器分析 | 请求/命令被真实程序接受；实际取到输入；媒体服务有分析输出；网页播放；有同任务结构化结果 |
| 开发板分析 | 播放确认是期望板端结果流；需要告警时能获得结构化结果/事件；不把原始视频冒充分析完成 |
| 告警 | 阈值/区域/时段/持续确认按约定生效；DB 有对应记录；图可访问；原网页通知、历史、预览一致 |
| 修改及停止 | 修改配置后结果按新配置判断；停止后不再产生该任务的新告警；不误停其他观看者或任务 |
| 失败及恢复 | 算法不可达、流无 publisher、坏图、写库失败、服务重启均得到可解释状态，恢复后无错误关联 |

**仍缺的信息：** 新分析程序的真实调用示例及启动参数；板子的结果协议与类字典；算法输出视频是否画框及坐标尺度；Ubuntu 当前实际二进制/配置与这些归档的对应关系；实际 `s_mims_*` DDL；本期是否包含 IMS、护帮/跟机和多任务。它们影响接口选择和验收范围，但不妨碍先修正报告、理顺职责和完成本地适配测试。

## 8. 证据定位与复核记录

本文使用“证据 → 发现 → 调用路径/改进动作”组织结论；F01—F08 引用的 E 编号如下。提取文本的 P 编号是 OOXML 段落序号，不是 Word 页码。

| 证据 | 来源及定位 |
|---|---|
| E01 | 用户 DOCX；[正文提取](D:/Go/workspace/gin/work/material-review-20260903/design.txt)，重点 P146—P163、P209—P212。旧设计是需求证据。 |
| E02 | `功能列表.xlsx` / `WEB组态AI视频监控系统`，报告中使用原 Excel 行号；[单元格提取](D:/Go/workspace/gin/work/material-review-20260903/功能列表.xlsx.txt)。 |
| E03 | `web组态软件问题列表.xlsx` / `工作表1`，第 2—22 行；[单元格提取](D:/Go/workspace/gin/work/material-review-20260903/web组态软件问题列表.xlsx.txt)。 |
| E04 | 原 ZIP 的[清单](D:/Go/workspace/gin/work/material-review-20260903/zip-manifest.txt)、[路由源码](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/routers/router.go:13)；[范围及 SQL 比较](D:/Go/workspace/gin/work/material-review-20260903/comparison.json)。 |
| E05 | 原 TAR 内层清单和扫描结果；[VMS 字节证据](D:/Go/workspace/gin/work/material-review-20260903/vms_server_Upgrade.tar.gz.evidence.json)、[WebMims 字节证据](D:/Go/workspace/gin/work/material-review-20260903/webMims_server_Upgrade.tar.gz.evidence.json)。命令模板 `./codec` 位于样本文件偏移 6433804，`-aimodel` 位于 6453825。偏移仅针对本样本，不是函数地址。 |
| E06 | ZIP [video_model.go](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/models/video_model.go:12)、[vms_client.go](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/clients/vms_client.go:23)、[video_protocol.go](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/protos/video_protocol.go:3)、[onvif_client.go](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/clients/onvif_client.go:1093)。 |
| E07 | ZIP [device_model.go](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/models/device_model.go:20)、[WS 拨号](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/models/device_model.go:150)、[初始化位置启动](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/models/position_model.go:1570)、[护帮判断](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/models/behavior_model.go:936)、[IMS 请求](D:/Go/workspace/gin/work/material-review-20260903/zip-source/mims/src/clients/ims_client.go:19)。 |
| E08 | 当前 [Service.Start](D:/Go/workspace/gin/ai-server/internal/task/service.go:51)、[请求准备](D:/Go/workspace/gin/ai-server/internal/task/algorithm_request.go:14)、[MediaClient](D:/Go/workspace/gin/ai-server/internal/task/media_client.go:36)、[WriteAlarm](D:/Go/workspace/gin/ai-server/internal/task/repository.go:79)。 |
| E09 | 当前 [main 装配与监听](D:/Go/workspace/gin/ai-server/cmd/ai/main.go:51)、[Hub](D:/Go/workspace/gin/ai-server/internal/ingest/hub.go:63)、[WS 接入](D:/Go/workspace/gin/ai-server/internal/ingest/ws.go:22)、[persist](D:/Go/workspace/gin/ai-server/internal/ingest/hub.go:164)、[图片保存](D:/Go/workspace/gin/ai-server/internal/ingest/filesaver.go:16)。 |
| E10 | 当前 [规则表](D:/Go/workspace/gin/ai-server/internal/judge/rules.go:12)、[Evaluate](D:/Go/workspace/gin/ai-server/internal/judge/evaluator.go:84)、[测试](D:/Go/workspace/gin/ai-server/internal/ingest/ingest_test.go:58)。 |
| E11 | 当前 [realtime](D:/Go/workspace/gin/internal/realtime/logic.go:130)、[告警图 URL 使用](D:/Go/workspace/gin/webconfigurationproject-main/src/views/main/alarm-query/config/columns.config.ts:20)、[设备分析类型](D:/Go/workspace/gin/webconfigurationproject-main/src/views/main/device-manage/device-manage.vue:140)、[路由](D:/Go/workspace/gin/internal/router/router.go:38)、[部署](D:/Go/workspace/gin/compose.yaml)、[Nginx](D:/Go/workspace/gin/deploy/nginx/webmims-docker.conf)。 |
| E12 | 本机 Go 1.25.3 源码 [encoding/json/decode.go](D:/App/go1.25.3.windows-amd64/go/src/encoding/json/decode.go:45)，明确说明忽略大小写匹配；以及 [最终审核原报告](D:/Go/workspace/gin/docs/2026-09-03_最终审核报告-复现差距与AI对接事实核定.md)。 |

本轮测试：在 `D:\Go\workspace\gin\ai-server` 执行 `go test ./...`，设置仓库内 GOCACHE/GOPATH、`GOPROXY=off`，退出码 0；docs、algorithm、config、ingest、judge、server、task 均通过，cmd/ai、database 无测试。没有新增测试或改写业务文件。

归档/资料复核脚本留在 [资料读取](D:/Go/workspace/gin/work/review_materials_20260903.py)、[TAR 检查](D:/Go/workspace/gin/work/review_archives_20260903.py)、[范围比较](D:/Go/workspace/gin/work/review_compare_20260903.py)。这些脚本读取用户提供的原路径，把结果写入本项目 `work/material-review-20260903`；它们不运行包内程序、不连接设备、不证明动态行为。

**最终建议：保留现有改造方向，修订“最终报告”的过时和过度绝对结论；以旧设计/功能表确定要复现的业务，以 ZIP 确定可复核的规则，以真实算法程序确定接入协议，以实际网页和告警记录确定是否完成。**
