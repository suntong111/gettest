# 接口 07：大屏标题配置 CRUD、RBAC 与数据真实性审计

## 1. 开发范围

接口地址：`/webMims/screen/title`

该接口同时被以下位置使用：

- 系统设置 → 标题设置；
- 主页大屏；
- 点播监控；
- 四画面护帮监控；
- 六画面护帮监控；
- 自动跟机监控；
- 顺槽支架监控。

本次完全按照现有前端请求和字段开发，没有修改 `webconfigurationproject-main` 下任何文件，也没有修改数据库表结构或字段。

实现的 CRUD：

| 功能 | 方法 | URL | 权限 |
| --- | --- | --- | --- |
| 查询标题 | GET | `/webMims/screen/title` | `500`、`800`、`810` 任意一个 |
| 新增标题 | POST | `/webMims/screen/title` | `500` |
| 修改标题 | PUT | `/webMims/screen/title` | `500` |
| 删除标题 | DELETE | `/webMims/screen/title?id={uuid}` | `500` |

## 2. 前端真实契约

前端 API 文件：

```text
webconfigurationproject-main/src/api/main/system-set/title-config.ts
```

前端类型：

```ts
interface ITitle {
  uuid: string
  screenType: string
  content: string
}

interface ITitleResult {
  total: number
  titleList: ITitle[]
}
```

标题设置页面先 GET，随后点击“确定”时对 `titleList` 中每条数据分别调用一次 PUT。后端必须支持逐条保存，不能要求前端改成批量请求。

## 3. 独立 MVC 结构

本接口使用独立包 `internal/screentitle`，没有写入其他页面模块。

### 3.1 Model

| 文件 | 内容 |
| --- | --- |
| `internal/screentitle/model_title.go` | 标题响应模型 `Title` |
| `internal/screentitle/model_request.go` | 新增模型 `CreateInput`、修改模型 `UpdateInput` |
| `internal/screentitle/errors.go` | 参数错误、不存在、类型重复等独立业务错误 |

### 3.2 Repository

文件：`internal/screentitle/repository.go`

| 方法 | 单一职责 |
| --- | --- |
| `NewRepository` | 初始化数据访问层 |
| `ListTitles` | 查询 `s_mims_screen_title` |
| `CreateTitle` | 生成 UUID 并新增标题 |
| `UpdateTitle` | 按 UUID 只更新 content |
| `DeleteTitle` | 按 UUID 精确删除 |
| `newUUID` | 生成 RFC 4122 v4 UUID |

Repository 只处理 SQL，不处理 Gin 请求和业务响应。

### 3.3 Logic

| 文件 | 方法 | 单一职责 |
| --- | --- | --- |
| `logic.go` | `ListTitles` | 查询并转换旧编码 |
| `logic.go` | `CreateTitle` | 校验长度、空值和类型唯一性 |
| `logic.go` | `UpdateTitle` | 校验 UUID、固定类型和内容 |
| `logic.go` | `DeleteTitle` | 校验 UUID 并删除 |
| `logic.go` | `validTitle` | 按表字段长度校验 |
| `logic_decode.go` | `decodeLegacyUnicode` | 把旧 `uXXXX` 文本解码为中文 |

Logic 不依赖 Gin，旧数据兼容没有放进 Handler 或 Repository。

### 3.4 Handler

| 文件 | Gin 方法 |
| --- | --- |
| `handler_list.go` | `List` |
| `handler_create.go` | `Create` |
| `handler_update.go` | `Update` |
| `handler_delete.go` | `Delete` |
| `handler.go` | 初始化、超时、错误映射、操作者提取 |

每个功能一个独立 Handler 方法和文件，方便后续单独维护。

### 3.5 路由和启动

| 文件 | 修改 |
| --- | --- |
| `internal/router/router.go` | 注册四条 `/webMims/screen/title` 路由并分别挂载读写 RBAC |
| `cmd/server/main.go` | 初始化 Repository、Logic、Handler 和两个权限中间件 |
| `internal/middleware/rbac.go` | 新增 `RequireAnyRight`，支持读取接口的多权限入口 |

## 4. 中文方法注释和 Gin 注释

`internal/screentitle` 中每个方法都有中文职责注释，包括私有方法：

- `requestContext`；
- `writeError`；
- `operator`；
- `validTitle`；
- `decodeLegacyUnicode`；
- `newUUID`。

四个 Gin Handler 还包含：

```text
@Summary
@Tags
@Param
@Success
@Failure
@Router
```

`router.go` 中每条路由上方也写明了方法、路径、用途和权限。

## 5. 数据库字段对应

表：`webmimsdb.s_mims_screen_title`。

| 前端字段 | 数据库字段 | 说明 |
| --- | --- | --- |
| `uuid` | `uuid` | varchar(64) 主键，新增时后端生成 |
| `screenType` | `screenType` | varchar(64)，大屏查找标题的稳定业务键 |
| `content` | `content` | varchar(256)，显示内容 |

数据库没有 `createTime`、`modifyTime`、`createUser`、`modifyUser` 字段，所以接口无法返回或记录这些数据。本次没有擅自增加字段。

## 6. GET `/webMims/screen/title`

请求：

```http
GET /webMims/screen/title
token: <JWT>
```

响应不增加 `{code,data}` 包装：

```json
{
  "total": 6,
  "titleList": [
    {
      "uuid": "3680381b-13c1-466d-958f-2527d1f58234",
      "screenType": "标题",
      "content": "Ai智能管理平台客户端"
    }
  ]
}
```

返回平铺数组，标题设置页面直接遍历，各个大屏通过 `screenType` 精确查找。

## 7. POST `/webMims/screen/title`

```http
POST /webMims/screen/title
Content-Type: application/json
token: <JWT>

{
  "screenType": "新增大屏-副标题",
  "content": "新增标题内容"
}
```

成功：

```json
{"msg":"新增成功"}
```

校验：

- `screenType`、`content` 不能为空；
- 去除首尾空格；
- `screenType` 最多 64 个 Unicode 字符；
- `content` 最多 256 个 Unicode 字符；
- 解码后的 `screenType` 不能重复；
- 后端生成 UUID。

类型重复返回 HTTP 409：

```json
{"msg":"标题类型已存在"}
```

## 8. PUT `/webMims/screen/title`

前端每个输入框保存时发送整条数据：

```http
PUT /webMims/screen/title
Content-Type: application/json
token: <JWT>

{
  "uuid": "3680381b-13c1-466d-958f-2527d1f58234",
  "screenType": "标题",
  "content": "新的平台标题"
}
```

成功：

```json
{"msg":"修改成功"}
```

`screenType` 是各个大屏写死匹配的业务键，页面也没有编辑该字段。因此 PUT 会校验它与当前 UUID 对应的类型一致，数据库只更新 `content`，避免误改类型后导致大屏标题消失。

数据库旧记录的 `screenType` 仍可以通过中文值正常校验，因为 Logic 先执行旧编码解码。

## 9. DELETE `/webMims/screen/title`

```http
DELETE /webMims/screen/title?id={uuid}
token: <JWT>
```

成功：

```json
{"msg":"删除成功"}
```

删除使用 UUID 精确定位。前端当前标题设置页面没有删除按钮，但 API 文件已经定义 remove，因此后端实现了对应 DELETE。

注意：数据库没有“系统标题不可删除”字段。删除前端正在使用的六种标题会让对应大屏显示空标题，因此生产操作需要谨慎。本次测试只删除自己创建的临时标题。

## 10. RBAC

### 10.1 读取权限

GET 同时被后台系统设置和多个大屏使用。如果只允许权限 `500`，只有监控权限 `810` 的用户打开大屏会无法获取标题。因此 GET 接受以下任意权限：

| 权限 | 含义 |
| --- | --- |
| `500` | 系统设置 |
| `800` | 主页大屏 |
| `810` | 监控大屏 |

### 10.2 写入权限

POST、PUT、DELETE 只允许权限 `500`。

| 场景 | 状态码 |
| --- | --- |
| token 缺失、失效、伪造或用户不存在 | 418 |
| 没有任一读取权限 | 403 |
| 有 `800/810` 但没有 `500`，尝试写入 | 403 |

权限每次请求实时查询当前数据库角色，不依赖 JWT 中可能过期的权限快照。

## 11. zap 日志

四个接口全部经过全局请求日志，记录方法、路径、状态码、响应大小、客户端 IP、请求 ID 和耗时。

业务日志分别记录：

- 查询返回数量；
- 新增标题类型和操作者 userId；
- 修改 UUID、标题类型和操作者 userId；
- 删除 UUID 和操作者 userId；
- 参数错误、数据库错误；
- token 失效和 RBAC 拒绝。

日志不记录完整 token。

## 12. 数据真实性审计

审计时间：2026-08-22。

### 12.1 当前真实数据

`s_mims_screen_title` 当前有 6 条真实配置，`screenType` 和 `content` 均没有 NULL 或空字符串。

经过兼容解码后，真实返回如下：

| screenType | content | 前端消费位置 |
| --- | --- | --- |
| 标题 | Ai智能管理平台客户端 | 五个监控大屏的主标题 |
| 四画面护帮监控-副标题 | 工作面护帮智能监控系统 | one-screen |
| 无护帮监控-副标题 | 工作面无护帮监控系统 | two-screen |
| 自动跟机监控-副标题 | 工作面自动跟机监控系统 | three-screen |
| 顺槽支架监控-副标题 | 工作面顺槽支架监控系统 | four-screen |
| 六画面护帮监控-副标题 | 六画面护帮监控 | five-screen |

前端当前引用的 1 个主标题和 5 个副标题都存在，没有缺少标题类型，也没有缺少内容。

### 12.2 数据库真实存在的旧编码问题

六条 `screenType` 和六条 `content` 在数据库中全部保存成了没有反斜杠的旧文本，例如：

```text
u6807u9898
Aiu667au80fdu7ba1u7406u5e73u53f0u5ba2u6237u7aef
```

它们分别表示：

```text
标题
Ai智能管理平台客户端
```

这不是本次伪造的数据，而是数据库原有数据。前端使用 `screenType === '标题'` 严格匹配，直接返回原值会匹配失败并显示空标题。

本次没有批量修改这六条数据库记录，而是在 Logic 层使用 `decodeLegacyUnicode` 兼容转换：

```text
u + 4位十六进制 → 对应 Unicode 字符
```

这样既保留原数据库，又能按前端要求返回正常中文。后续通过 POST 新增的内容直接保存 UTF-8；PUT 只更新 content，新内容也直接保存 UTF-8。

### 12.3 临时伪造数据

CRUD 联调时创建过一条临时标题：

```text
screenType = Codex临时标题_<时间戳>
content    = 临时标题内容
修改后     = 临时标题内容已修改
```

该数据只用于验证新增、查询、修改和删除，不是产品真实标题。测试结束已通过该记录 UUID 删除，最终临时标题剩余数量为 0。

RBAC 联调时还创建过只有权限 `810` 的临时角色和用户，用于确认“可以读取、不能写入”。测试结束后也已删除。

本文档请求示例中的“新增大屏-副标题”“新的平台标题”等是接口格式示例，不代表数据库存在这些记录。

### 12.4 后端写死的规则

| 固定内容 | 原因 |
| --- | --- |
| GET 权限 `500/800/810` 任意一个 | 标题接口被系统设置和大屏共同调用 |
| 写权限 `500` | 标题编辑属于系统设置 |
| `screenType` PUT 时不可改名 | 各大屏使用固定中文字符串查找 |
| `screenType` 64 字符、content 256 字符 | 对应现有数据库 varchar 长度 |
| 旧编码正则 `u[0-9A-Fa-f]{4}` | 兼容数据库当前实际格式 |
| UUID v4 | 数据库只定义字符串主键，没有自增 ID |
| 成功文字“新增成功/修改成功/删除成功” | 配合前端现有 Promise 成功提示 |

这些是接口协议和保护规则，不是伪造标题业务内容。

### 12.5 当前缺少的数据和能力

当前六个前端使用的标题值齐全，但数据库结构仍缺少以下能力：

1. 没有创建时间和修改时间字段；
2. 没有创建人和修改人字段；
3. 没有数据库级 `screenType` 唯一约束，目前由 Logic 检查；
4. 没有标题历史版本和回滚能力；
5. 没有“系统必需标题”标记，无法在数据库层区分能否删除；
6. 没有语言、主题、字体、颜色等配置字段；这些样式仍由前端 CSS 固定；
7. 数据库存量仍是旧 `uXXXX` 格式，只做了读取兼容，没有执行数据迁移。

本次遵守“不修改数据库字段”的要求，没有擅自增加以上字段。

## 13. 本地验证结果

- `gofmt`：通过；
- `go test ./...`：通过；
- `go vet ./...`：通过；
- 通过 `http://localhost:8080/webMims/screen/title` 前端代理测试；
- 初始真实数量 6；
- 旧主标题成功解码为“标题”；
- 主标题内容成功解码为“Ai智能管理平台客户端”；
- “四画面护帮监控-副标题”等中文类型可以被前端精确匹配；
- 新增成功；
- 修改成功并返回新内容；
- 删除成功；
- 创建重复“标题”返回 HTTP 409；
- 只有权限 `810` 的用户 GET 返回 HTTP 200；
- 只有权限 `810`、没有 `500` 的用户 PUT 返回 HTTP 403；
- 不带 token 返回 HTTP 418；
- 临时标题、角色和用户全部清理，剩余测试数据 0。

