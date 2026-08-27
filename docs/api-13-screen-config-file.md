# API 13：区域组态文件（screenConfigFile）

## 1. 接口用途与结论

`/webMims/screenConfigFile` 不是视频接口，也不是从硬件取数据的接口。它用于保存和读取 Vue 组态编辑器生成的整页 JSON，JSON 中包含页面标题、公共样式、组件列表以及每个组件的配置。

查询参数虽然叫 `fileName`，但前端实际传入的是区域编号 `bss_place.placeId`。例如：

```text
fileName=c142c04b-28d0-4c24-b551-65845f4786f3
```

本地数据库中该编号对应：

| 数据库字段 | 当前真实值 |
| --- | --- |
| `bss_place.placeId` | `c142c04b-28d0-4c24-b551-65845f4786f3` |
| `bss_place.name` | `测试` |
| `bss_place.mainPage` | `1`，当前主页区域 |
| `bss_place.configFile` | `NULL` |

结论：区域页面存在，前端路由也存在，但这个区域当前缺少已保存的组态 JSON 文件。因此 GET 返回 `404 {"msg":"组态文件不存在"}` 是真实缺失结果，不返回后端伪造的空页面。编辑页第一次点击“保存”后，POST 才会创建真实文件并写入数据库关联。

## 2. 前端实际调用（未修改前端）

前端文件：

- `webconfigurationproject-main/src/api/screen/screen.ts`
- `webconfigurationproject-main/src/views/edit/edit.vue`
- `webconfigurationproject-main/src/views/screen/screen.vue`

实际只有两个请求：

| 方法 | 地址 | 用途 |
| --- | --- | --- |
| GET | `/webMims/screenConfigFile?fileName={placeId}` | 编辑页回显、主页/预览页渲染 |
| POST | `/webMims/screenConfigFile?fileName={placeId}` | 新增或覆盖整页组态 JSON |

前端没有调用 PUT 或 DELETE，所以本次没有凭空增加前端不会使用的接口。CRUD 中的 Create 和 Update 由同一个 POST 保存方法完成，Read 由 GET 完成；Delete 当前缺少前端入口和产品规则。

## 3. 数据存储和关联方式

没有修改任何数据库字段，也没有新建数据库表。

```text
bss_place.placeId
        │ 查询 fileName
        ▼
bss_place.configFile ─────► data/screen-config/{placeId}.json
```

保存成功后：

- JSON 原文保存在 `data/screen-config/{placeId}.json`；
- `bss_place.configFile` 保存 `{placeId}.json` 文件引用；
- 读取时先确认区域存在，再使用数据库中的 `configFile` 读取文件；
- 可通过环境变量 `SCREEN_CONFIG_DIR` 修改文件根目录，默认值为 `data/screen-config`；
- 后端保留组件 JSON 中所有未知字段，不重新拼装或删减组件配置。

## 4. GET 获取组态文件

```http
GET /webMims/screenConfigFile?fileName=c142c04b-28d0-4c24-b551-65845f4786f3
token: <登录返回的 token>
```

成功时直接返回原始页面对象，不增加 `data`、`list` 或 `msg` 外层，严格配合前端的 `pageData = res`：

```json
{
  "title": "主页标题",
  "subTitle": "副标题",
  "elements": [],
  "disableDragZoom": false,
  "cameraAlarmAutoPlay": true,
  "commonStyle": {
    "background-color": "#0a1929",
    "background-image": ""
  }
}
```

当前 UUID 的真实响应：

```http
HTTP/1.1 404 Not Found
```

```json
{"msg":"组态文件不存在"}
```

## 5. POST 新增或覆盖组态文件

```http
POST /webMims/screenConfigFile?fileName=c142c04b-28d0-4c24-b551-65845f4786f3
token: <登录返回的 token>
Content-Type: application/json
```

请求体就是前端 `handleJs(this.pageData)` 生成的完整对象。成功响应：

```json
{"msg":"保存成功"}
```

保存规则：

- 区域必须已存在；
- 请求必须是 JSON 对象；
- 必须包含 `elements` 数组和 `commonStyle` 对象，这是现有前端加载逻辑必需的数据；
- 最大 10 MB；
- 使用临时文件完成完整写入后再替换目标文件；
- 拒绝 `../`、路径分隔符等目录穿越参数。

## 6. RBAC 权限

| 方法 | 权限 | 原因 |
| --- | --- | --- |
| GET | `200` 或 `800` 任意一个 | 区域组态编辑页权限为 200，主页展示页权限为 800 |
| POST | `200` | 只有区域组态编辑用户可以保存页面 |

未登录或 token 失效维持项目现有格式：HTTP 418；无相应权限返回 HTTP 403。

## 7. MVC 代码位置

本接口使用独立 `internal/screenconfig` 包，没有写入其他页面模块。

| 层 | 文件 | 职责 |
| --- | --- | --- |
| Model | `internal/screenconfig/model.go` | 查询参数、页面文档和数据库关联模型 |
| Controller | `internal/screenconfig/handler.go` | 公共错误处理、超时和操作者读取 |
| Controller | `internal/screenconfig/handler_get.go` | GET 单独方法、Gin/Swagger 中文注释、zap 日志 |
| Controller | `internal/screenconfig/handler_save.go` | POST 单独方法、大小限制、Gin/Swagger 中文注释、zap 日志 |
| Logic | `internal/screenconfig/logic.go` | 区域编号、JSON 结构和保存流程校验 |
| Repository | `internal/screenconfig/repository.go` | 查询区域、更新 `bss_place.configFile` |
| Storage | `internal/screenconfig/storage.go` | JSON 文件安全读取和落盘 |
| Route | `internal/router/router.go` | 注册 GET/POST 和各自 RBAC |
| Wiring | `cmd/server/main.go` | 创建 Repository、Storage、Logic、Handler |
| Config | `config/config.go` | 增加 `SCREEN_CONFIG_DIR` 配置，不涉及数据库结构 |
| Audit | `internal/logmanage/audit.go` | 日志管理操作名增加“组态文件管理” |

## 8. 日志

两个接口都有业务 zap 日志：

- GET 成功：区域 ID、区域名称、返回字节数；
- GET 失败：区域 ID、明确错误；
- POST 成功：操作者、区域 ID、区域名称、文件引用、文件大小；
- POST 失败：区域 ID、参数或业务错误；
- 全局请求日志继续记录 method、path、query、status、IP、耗时；
- `sys_log` 审计记录名称为“组态文件管理”。

日志不记录完整页面 JSON，避免超大组件配置进入日志或泄露页面内容。

## 9. 缺失、伪造、写死数据记录

### 当前缺失

- 区域 `c142c04b-28d0-4c24-b551-65845f4786f3` 的 `bss_place.configFile` 为 `NULL`；
- `data/screen-config` 下没有该区域的 JSON 文件；
- 所以当前缺少页面标题、样式、elements 组件及组件配置等全部组态内容；
- 前端有 `/edit?id={placeId}` 编辑页面和 `/screen?id={placeId}` 展示页面，不是缺少 Vue 页面；
- 前端没有删除组态文件的按钮/API，也没有删除后区域字段如何处理的规则，因此未实现 DELETE。

### 未伪造

- 没有向数据库插入默认组态；
- 没有生成空 `elements` 页面冒充真实页面；
- 没有把示例响应保存到本地区域；
- 没有写死标题、背景、组件或区域 UUID。

### 固定规则（不是业务数据）

- 默认目录 `data/screen-config`；可由 `SCREEN_CONFIG_DIR` 覆盖；
- 单个 JSON 最大 10 MB；
- 保存文件名按真实 `placeId + ".json"` 生成；
- 数据库和 JSON 内容均不使用后端默认业务值。

## 10. 验证结果

- `gofmt` 已执行；
- `go test ./...` 全部通过；
- Gin 路由已确认注册 GET 和 POST；
- 使用当前 admin token 实测缺失配置 GET：HTTP 404，`组态文件不存在`；
- 实测不完整 JSON POST：HTTP 400，`组态文件参数错误`，未产生文件、未修改数据库；
- 实测 `fileName=../bad`：HTTP 400，目录穿越被拒绝；
- 未执行有效 POST，因为当前没有真实页面 JSON，避免为了测试而写入伪造数据。
