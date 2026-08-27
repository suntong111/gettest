# API-10：监控大屏视频窗口配置

## 1. 本次范围

本次只修改 Gin 后端和本文档，**没有修改任何 Vue 前端文件**。

前端页面：`http://localhost:8080/#/main/twoScreen`（监控大屏播放器区域）

前端实际使用以下 5 个接口：

| 功能 | 方法 | 地址 | 权限 |
| --- | --- | --- | --- |
| 分页查询窗口配置 | GET | `/webMims/screen/video` | `810` |
| 新增单个窗口配置 | POST | `/webMims/screen/video` | `810` |
| 修改单个窗口配置 | PUT | `/webMims/screen/video` | `810` |
| 删除单个窗口配置 | DELETE | `/webMims/screen/video?id={uuid}` | `810` |
| 一键播放/一键停止 | POST | `/webMims/screen/videoList` | `810` |

前端请求入口保持原样：

- `webconfigurationproject-main/src/api/two-screen/two-screen.ts`
- `webconfigurationproject-main/src/api/five-screen/five-screen.ts`

## 2. 后端增加和修改的位置

### 2.1 独立 MVC 模块

新增目录 `internal/screenvideo`，没有和原来的点播模块 `internal/video` 混写。

| 层 | 文件 | 职责 |
| --- | --- | --- |
| Model | `model_video.go` | 定义返回给前端的窗口记录 |
| Model | `model_request.go` | 分开定义列表、新增、修改、批量请求模型 |
| Model | `errors.go` | 定义参数、设备不存在、记录不存在、通道冲突错误 |
| Repository | `repository.go` | 访问 `s_mims_screen_video`、检查 `s_mims_device`、事务批量替换 |
| Logic | `logic.go` | 分页、字段、设备关联、通道唯一性、screenType 隔离等业务校验 |
| Controller | `handler_list.go` | GET 列表方法 |
| Controller | `handler_create.go` | POST 新增方法 |
| Controller | `handler_update.go` | PUT 修改方法 |
| Controller | `handler_delete.go` | DELETE 删除方法 |
| Controller | `handler_batch.go` | POST 批量替换/停止方法 |
| Controller 公共部分 | `handler.go` | 超时、错误响应、操作者读取 |

每个后端方法均增加中文说明；5 个 Gin 方法均增加包含 `@Summary`、`@Tags`、参数、成功/失败状态和 `@Router` 的接口注释。

### 2.2 启动和路由

- `cmd/server/main.go`：新增 Repository、Logic、Handler 的独立装配，并创建权限 `810` 中间件。
- `internal/router/router.go`：注册 5 条路由；该组所有方法统一经过 JWT 和 `810` RBAC 校验。

## 3. 数据库字段对应关系

接口读取和写入现有表 `s_mims_screen_video`，**没有新增、删除或修改数据库字段**。

| 前端/JSON 字段 | 数据库字段 | 用途 | 是否真实写库 |
| --- | --- | --- | --- |
| `uuid` | `uuid varchar(64)` | 窗口配置主键 | 是，后端生成 RFC 4122 v4 UUID |
| `channelId` | `channelId int` | 播放窗口编号 | 是 |
| `deviceUuid` | `deviceUuid varchar(64)` | 关联设备 UUID | 是，并检查 `s_mims_device.uuid` 是否存在 |
| `subType` | `subType varchar(64)` | `main` 主码流或 `sub` 子码流 | 是 |
| `screenType` | `screenType varchar(64)` | 区分两屏和五屏配置 | 是 |

查询时用 `COALESCE` 把历史 NULL 字段转为空字符串，避免前端收到 `null`。列表按 `channelId`、`uuid` 排序。

## 4. screenType 的关联规则

同一张表被两个现有前端页面复用：

| 页面 | 前端发送的 `screenType` | 后端处理 |
| --- | --- | --- |
| 两屏监控页面 | 不传或传空字符串 | 只查询/修改空类型记录 |
| 五屏页面 | `screen6` | 只查询/修改 `screen6` 记录 |

列表总数、列表数据、通道冲突判断和批量替换都按 `screenType` 隔离。修改时禁止把已有 UUID 从一种大屏类型移动到另一种类型，避免两屏和五屏数据串页。

## 5. GET `/webMims/screen/video`

前端请求：

```http
GET /webMims/screen/video?page=1&pageSize=16
token: {登录 token}
```

响应格式严格匹配 `IVideoResult`：

```json
{
  "total": 0,
  "screenVideoList": []
}
```

有配置时单项格式为：

```json
{
  "uuid": "配置 UUID",
  "deviceUuid": "设备 UUID",
  "channelId": 1,
  "subType": "sub",
  "screenType": ""
}
```

分页默认值为 `page=1`、`pageSize=16`。当前前端播放器先读取全局 `maxVideoNum`，然后用该数量请求本接口。

## 6. POST `/webMims/screen/video`

两屏页面新增请求：

```json
{
  "channelId": 1,
  "deviceUuid": "真实设备 UUID",
  "subType": "sub"
}
```

五屏页面会额外发送：

```json
{
  "screenType": "screen6"
}
```

成功响应：

```json
{
  "uuid": "新生成的配置 UUID"
}
```

返回 `uuid` 很重要：现有 Vue 会立即把 `res.uuid` 写回播放器窗口，后续修改和关闭均依赖它。

## 7. PUT `/webMims/screen/video`

请求：

```json
{
  "uuid": "现有配置 UUID",
  "channelId": 1,
  "deviceUuid": "真实设备 UUID",
  "subType": "sub",
  "screenType": ""
}
```

成功仍返回同一个 UUID：

```json
{
  "uuid": "现有配置 UUID"
}
```

## 8. DELETE `/webMims/screen/video`

请求：

```http
DELETE /webMims/screen/video?id={配置 UUID}
```

成功响应：

```json
{
  "msg": "删除成功"
}
```

## 9. POST `/webMims/screen/videoList`

一键播放请求：

```json
{
  "screenVideoList": [
    {"deviceUuid": "设备 UUID 1", "channelId": 1},
    {"deviceUuid": "设备 UUID 2", "channelId": 2}
  ],
  "subType": "sub",
  "screenType": ""
}
```

一键停止请求：

```json
{
  "screenVideoList": [],
  "subType": "sub",
  "screenType": ""
}
```

后端在一个数据库事务中先删除该 `screenType` 的旧配置，再写入整批新配置。任意设备或字段校验失败时不删除旧配置；空数组会只删除该类型配置，符合前端“一键停止”的行为。

成功响应：

```json
{
  "msg": "配置成功"
}
```

## 10. RBAC 和日志

### RBAC

- 5 个接口全部要求有效 JWT；缺少/失效 token 返回 HTTP `418`。
- 当前角色必须含权限编号 `810`（数据库权限名称为“监控大屏”）；没有权限返回 HTTP `403`。
- `s_mims_screen_video` 没有用户字段，因此权限 `810` 管理的是共享大屏配置，不是个人配置。

### zap 日志

每个接口均记录日志：

- 列表：操作者、screenType、总数、返回数量；
- 新增/修改：操作者、配置 UUID、设备 UUID、通道、screenType；
- 删除：操作者和配置 UUID；
- 批量：操作者、screenType、数量、是否为一键停止；
- 参数错误、RBAC 拒绝和数据库错误也分别记录 warning/error 日志。

全局请求日志还记录 HTTP 方法、路径、状态码、耗时和客户端地址。

## 11. 当前真实数据、伪造数据和写死数据

### 11.1 当前真实数据

完成测试并清理后，通过前端代理实际查询：

```json
{
  "total": 0,
  "screenVideoList": []
}
```

即当前 `s_mims_screen_video` 没有真实窗口绑定。数据库设备表存在真实设备，可用于后续人工配置；后端只允许写入设备表中确实存在的 UUID。设备离线不阻止保存，因为窗口布局和设备当前在线状态不是同一件事。

因此页面当前能生成 16 个播放占位窗口，但没有配置设备的视频窗口不会自动点播。这不是后端伪造空数据，而是数据库现状。

### 11.2 本次临时伪造数据

为验证 CRUD 使用过以下隔离测试值：

- `screenType=codex_screenvideo_test`；
- `screenType=codex_delete_test`；
- 真实设备表中的两个 UUID；
- 通道 1、2，码流 `sub`/`main`；
- 后端临时生成的测试配置 UUID。

这些仅用于接口测试，已通过批量空列表或 DELETE 全部清除。没有向默认空 `screenType` 或 `screen6` 留下伪造数据。

### 11.3 前端或后端固定规则

| 固定项 | 来源/原因 |
| --- | --- |
| 权限编号 `810` | 数据库现有“监控大屏”权限 |
| 两屏 `screenType=""` | 两屏前端现有请求固定行为 |
| 五屏 `screenType="screen6"` | 五屏前端 API 现有固定值 |
| 一键播放 `subType="sub"` | 两屏前端现有固定值 |
| 空窗口默认 `subType="sub"` | 播放器组件现有默认值 |
| 批量通道为 `index+1` | 两屏前端按设备排序后现有生成规则 |
| 后端只接受 `main`/`sub` | 与现有 `/webMims/video` 点播语义保持一致 |
| 默认分页 `1/16` | 当前接口地址和播放器最大窗口配置 |
| 同 screenType 通道唯一 | 防止一个播放器通道出现两条配置 |

接口没有写死任何视频 URL，也没有伪造设备、窗口或播放状态。真正播放时仍由已有 `POST /webMims/video` 返回 RTMP/HTTP-FLV/HLS 地址。

## 12. 数据库目前缺少的数据和约束

现有表可以满足前端基本 CRUD，但还缺少：

1. 当前没有任何真实窗口配置，所以页面没有可自动播放的设备。
2. `deviceUuid` 没有数据库外键；本次只在业务层校验设备存在。
3. `(screenType, channelId)` 没有数据库唯一索引；本次在业务层检查，极端并发写入仍建议以后补唯一索引。
4. 表中没有创建人、修改人、创建时间、修改时间，无法做数据库级操作审计。
5. 表中没有用户名或用户 ID，无法区分每个用户的独立视频窗口布局；目前属于共享布局。
6. `screenType` 没有字典表或枚举约束，只能按前端现有空值和 `screen6` 约定处理。
7. 表中没有设备名称、区域名称和在线状态；这些应从设备/区域接口查询，不应重复写进窗口表。
8. 表中没有流地址；流地址来自独立点播接口和媒体服务，不属于本表。
9. 数据库没有通道上限约束；后端当前限制为正整数且不超过 10000，前端实际展示上限来自 `s_mims_screen_video_split.maxVideoNum`（当前已知配置为 16）。
10. 删除设备时数据库没有外键级联规则，可能留下历史窗口配置；本接口读取时仍会返回已有记录，后续可决定是否补清理策略。

本次遵守“不修改数据库字段”，没有增加索引、外键、审计列或字典表。

## 13. 验证结果

- `go test ./...`：通过；
- Gin 新版本已启动在 `8092`；
- 通过 `http://localhost:8080` 前端代理验证，不是绕过前端代理直接测试；
- 无 token：HTTP `418`；
- GET 默认两屏列表：HTTP `200`，`total=0`、空数组；
- POST 新增：HTTP `200`，正确返回新 UUID；
- PUT 修改：HTTP `200`，正确返回原 UUID；
- GET 测试 screenType：能查询修改后的真实数据库值；
- 相同 screenType、相同 channelId 重复新增：HTTP `409`；
- 不存在的设备 UUID：HTTP `400`；
- DELETE：HTTP `200`，返回“删除成功”；
- 批量替换：HTTP `200`，两条数据均写入并按通道排序；
- 空列表停止：HTTP `200`，测试 screenType 数据归零；
- 测试数据已清理，默认两屏列表仍为 0 条；
- 前端文件未修改。
