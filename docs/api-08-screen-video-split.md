# 接口 08：全局视频分屏配置、RBAC 与数据真实性审计

## 1. 接口确认

用户消息中的显示文字仍是 `/webMims/screen/title`，但实际链接目标和本次开发对象是：

```text
/webMims/screen/videoSplit
```

本次没有重复修改已经完成的标题接口。

前端文件：

```text
webconfigurationproject-main/src/api/main/system-set/video-config.ts
webconfigurationproject-main/src/views/main/system-set/cpns/video-config.vue
webconfigurationproject-main/src/views/two-screen/cpns/player.vue
```

没有修改任何前端文件，也没有修改数据库表或字段。

## 2. 为什么该配置不是四方法列表 CRUD

`s_mims_screen_video_split` 是全局单例配置，不是可分页的业务列表。现有前端只定义两个方法：

| 功能 | 方法 | URL | 权限 |
| --- | --- | --- | --- |
| 查询全局配置 | GET | `/webMims/screen/videoSplit` | `500` 或 `810` |
| 保存全局配置 | POST | `/webMims/screen/videoSplit` | `500` |

前端没有定义 PUT、DELETE，也没有新增多条配置或删除配置的页面按钮。POST 的含义是保存现有单例，而不是插入第二条记录。

为了严格配合前端，本次没有虚构前端不会调用的 PUT、DELETE。对这个页面而言，GET + POST 已覆盖读取和修改配置的完整功能。

## 3. 独立 MVC 结构

本接口单独使用 `internal/videosplit` 包，没有和标题、报警、区域等模块混写。

### 3.1 Model

| 文件 | 内容 |
| --- | --- |
| `internal/videosplit/model_config.go` | 数据库配置响应模型 `Config` |
| `internal/videosplit/model_request.go` | 页面实际保存模型 `SaveInput` |
| `internal/videosplit/errors.go` | 参数错误、数据缺失、多条单例错误 |

数字字段使用指针返回，以保留数据库真实 `NULL`。这样前端已有的 `??` 回退逻辑可以正常工作，后端不会把缺失数据伪造成 0。

### 3.2 Repository

文件：`internal/videosplit/repository.go`

| 方法 | 单一职责 |
| --- | --- |
| `NewRepository` | 初始化数据访问层 |
| `GetConfig` | 统计并读取唯一配置 |
| `SaveConfig` | 按唯一 UUID 更新两个页面字段 |

Repository 会检查记录数量：

- 0 条：返回配置不存在；
- 1 条：正常读取或保存；
- 多于 1 条：返回 409，不猜测应该使用哪一条。

### 3.3 Logic

文件：`internal/videosplit/logic.go`

| 方法 | 单一职责 |
| --- | --- |
| `NewLogic` | 初始化业务层 |
| `GetConfig` | 返回数据库真实配置 |
| `SaveConfig` | 校验范围、读取单例 UUID、执行保存 |

### 3.4 Handler

| 文件 | Gin 方法 |
| --- | --- |
| `handler_get.go` | `Get` |
| `handler_save.go` | `Save` |
| `handler.go` | 初始化、超时、错误映射、操作者提取 |

每个功能独立文件和独立方法。

### 3.5 路由与启动

| 文件 | 修改 |
| --- | --- |
| `internal/router/router.go` | 注册 GET、POST 两条精确路由，并分别挂载读写 RBAC |
| `cmd/server/main.go` | 初始化 Repository、Logic、Handler 和 RBAC |

## 4. 中文方法注释和 Gin 注释

`internal/videosplit` 中所有方法都有中文职责注释，包括：

- `NewRepository`；
- `GetConfig`；
- `SaveConfig`；
- `NewLogic`；
- `NewHandler`；
- `requestContext`；
- `writeError`；
- `operator`；
- 两个 Gin Handler。

Gin Handler 还写有：

```text
@Summary
@Tags
@Param
@Success
@Failure
@Router
```

`router.go` 的每条路由上方也有中文方法、路径、用途和权限说明。

## 5. 数据库字段对应

数据库表：`webmimsdb.s_mims_screen_video_split`。

| 响应字段 | 数据库字段 | 前端用途 |
| --- | --- | --- |
| `uuid` | `uuid` | 单例记录主键；前端不编辑 |
| `maxVideoNum` | `maxVideoNum` | 系统设置展示；监控播放器总通道数量 |
| `videoSplitType` | `videoSplitType` | 用户没有个人配置时的默认分屏布局 |
| `pollInterval` | `pollInterval` | 系统设置展示和保存轮询秒数 |

系统设置页面 POST 实际只发送：

```json
{
  "maxVideoNum": 16,
  "pollInterval": 60
}
```

它不发送 `uuid` 和 `videoSplitType`。后端先读取唯一配置 UUID，再只更新 `maxVideoNum`、`pollInterval`，不会把现有 `videoSplitType` 清空或重置。

## 6. GET `/webMims/screen/videoSplit`

```http
GET /webMims/screen/videoSplit
token: <JWT>
```

当前真实响应：

```json
{
  "uuid": "4b3a44d6-58c7-4eb9-b059-38cc0386844a",
  "maxVideoNum": 16,
  "videoSplitType": 4,
  "pollInterval": 60
}
```

响应是前端直接解构的平铺结构，不增加 `data`、`list`、`code` 包装。

数据缺失时返回 HTTP 404，不用后端写死值伪造一条配置。数据出现多条时返回 HTTP 409，要求先清理单例数据。

## 7. POST `/webMims/screen/videoSplit`

```http
POST /webMims/screen/videoSplit
Content-Type: application/json
token: <JWT>

{
  "maxVideoNum": 16,
  "pollInterval": 60
}
```

成功：

```json
{"msg":"保存成功"}
```

校验范围：

| 字段 | 范围 |
| --- | --- |
| `maxVideoNum` | 1～10000 |
| `pollInterval` | 1～86400 秒 |

参数错误返回 HTTP 400。POST 不创建第二条记录，不修改 `videoSplitType`。

## 8. RBAC

### 8.1 GET

GET 同时被系统设置和监控大屏播放器调用，因此允许：

- `500`：系统设置；
- `810`：监控大屏。

拥有任意一个即可读取。

### 8.2 POST

保存配置只允许系统设置权限 `500`。

| 场景 | 状态码 |
| --- | --- |
| token 缺失、失效、伪造或用户不存在 | 418 |
| 没有 `500/810`，尝试读取 | 403 |
| 有 `810`、没有 `500`，尝试保存 | 403 |

## 9. zap 日志

两个接口均记录全局 HTTP 日志：方法、路径、状态码、响应大小、IP、请求 ID 和耗时。

业务日志记录：

- 查询的配置 UUID、最大视频数、分屏类型、轮询时间；
- 保存操作者 userId、最大视频数、轮询时间；
- 参数错误；
- 缺少配置；
- 多条单例异常；
- 数据库错误和 RBAC 拒绝。

日志不记录完整 token。

## 10. 数据真实性审计

审计时间：2026-08-22。

### 10.1 当前真实全局配置

数据库当前只有 1 条 `s_mims_screen_video_split`：

| 字段 | 真实值 | 是否伪造 |
| --- | ---: | --- |
| `uuid` | `4b3a44d6-58c7-4eb9-b059-38cc0386844a` | 否，数据库原值 |
| `maxVideoNum` | 49 | 否，由真实 7×7 用户布局从原 16 向上扩容 |
| `videoSplitType` | 4 | 否，数据库原值 |
| `pollInterval` | 60 | 否，数据库原值 |

本次没有插入或删除这条配置。早期联调时原值为 16、4、60；7×7 修复后真实值为 49、4、60。

### 10.2 当前真实用户分屏配置

`bss_user_split` 当前有一条：

```text
username = admin
splitType = 77
```

播放器优先使用用户分屏配置：

```text
userSplitList[0].splitType
  优先于
videoSplitType
```

因此 admin 当前实际使用 `splitType=77`（7×7），不会使用全局 `videoSplitType=4`。这条用户数据不是伪造数据。

`/webMims/screen/userSplit` 是另一个独立功能，不属于本次 `/screen/videoSplit` 接口范围，尚未在本模块实现。

### 10.3 临时伪造数据

视频分屏配置本身没有使用伪造记录，也没有临时更改真实数值。

RBAC 联调临时创建过：

- 一个只有权限 `810` 的角色；
- 一个使用该角色的临时用户。

它们仅用于验证“可以 GET、不能 POST”，测试完成已删除。

文档中的其他请求数值如果与当前 16、60 不同，只是格式示例，不代表数据库存在另一条配置。

### 10.4 前端和后端中写死的规则

#### 后端规则

| 固定规则 | 原因 |
| --- | --- |
| GET 权限为 `500/810` 任意一个 | 系统设置和监控大屏共同调用 |
| POST 权限为 `500` | 只有系统设置可保存全局配置 |
| `maxVideoNum` 最大 10000 | 防止异常数量造成数据库和页面资源问题 |
| `pollInterval` 最大 86400 秒 | 限制为最多一天 |
| 单例数量必须等于 1 | 当前业务只有一份全局配置 |
| 不自动补默认记录 | 避免用写死值伪造数据库缺失数据 |
| 保存时保留 `videoSplitType` | 前端表单没有提交该字段 |

#### 前端现有写死值

以下值在前端代码中，不是本次 Gin 后端新增：

| 位置 | 写死值 |
| --- | --- |
| 系统设置初始值 | `maxVideoNum=4`、`pollInterval=1` |
| 系统设置 GET 空值回退 | 两项均回退为 1 |
| 播放器 maxVideoNum 空值回退 | 100 |
| 播放器分屏空值回退 | 22，即 2×2 |
| `videoSplitType=4` | 映射为 2×2 |
| `videoSplitType=6` | 映射为 3×2 |
| `videoSplitType=12` | 映射为 4×3 |
| 其他两位分屏值 | 第一位行数、第二位列数 |

后端只返回数据库真实值，不复制这些前端回退值。

### 10.5 当前缺少的数据和能力

1. 数据库没有单例唯一约束，理论上可以插入多条；当前由后端检测并返回 409。
2. 数据库没有创建时间、修改时间、创建人、修改人字段。
3. 系统设置页面没有 `videoSplitType` 输入项，因此无法在该页面修改全局默认布局。
4. 用户个人布局由 `/webMims/screen/userSplit` 和 `bss_user_split` 管理，属于后续独立接口。
5. `pollInterval` 当前只在系统设置页面读取和保存；现有前端其他代码没有实际使用它执行轮询。
6. 没有配置历史、审计和回滚能力。
7. 没有数据库约束保证 `maxVideoNum` 能被当前分屏格子数整除；播放器最后一页会按剩余数量显示。
8. 没有记录配置适用的大屏类型，当前是一份全局配置。

本次遵守“不修改数据库字段”的要求，没有擅自增加以上字段。

## 11. 本地验证结果

- `gofmt`：通过；
- `go test ./...`：通过；
- `go vet ./...`：通过；
- Gin 成功注册 GET、POST 两条精确路由；
- 通过 `http://localhost:8080/webMims/screen/videoSplit` 前端代理验证；
- 初次验证 GET 返回当时真实 UUID、16、4、60；7×7 修复后返回 UUID、49、4、60；
- POST 使用相同真实值返回“保存成功”；
- POST 后 `videoSplitType` 仍为 4，没有被清空；
- 系统设置 POST 验证时保持原配置；随后用户 7×7 保存把最大窗口数向上扩容为 49；
- 非法 `maxVideoNum=0` 返回 HTTP 400；
- 只有权限 `810` 的用户 GET 返回 HTTP 200；
- 只有权限 `810`、没有 `500` 的用户 POST 返回 HTTP 403；
- 不带 token GET 返回 HTTP 418；
- 临时角色和用户已删除，没有留下 RBAC 测试数据。

## 12. 2026-08-22：与个人 7×7 布局联动后的数据变化

`/screen/userSplit` 保存个人布局时，现在会保证本表 `maxVideoNum` 至少能够容纳完整的行×列窗口。原因是播放器在读取个人布局以前，先用本接口的 `maxVideoNum` 创建窗口数量。

admin 当前真实布局为 `splitType=77`，需要 `7×7=49` 个窗口。原 `maxVideoNum=16` 只能创建 16 个位置，导致 7×7 布局纵向不完整。修复验证后，本表真实值已从 16 提升为 49：

```json
{
  "uuid": "4b3a44d6-58c7-4eb9-b059-38cc0386844a",
  "maxVideoNum": 49,
  "videoSplitType": 4,
  "pollInterval": 60
}
```

该联动只在保存个人布局时向上扩大 `maxVideoNum`，不会因选择较小布局自动缩小，也没有修改 `videoSplitType` 或 `pollInterval`。这是数据库真实值更新，不是伪造或写死响应。
