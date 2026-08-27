# 接口 09：用户分屏配置、越权保护、RBAC 与数据真实性审计

## 1. 开发范围

接口：

```text
/webMims/screen/userSplit
```

该接口用于点播监控页面保存每个用户自己的行×列分屏布局。本次没有修改任何前端文件，也没有修改数据库表或字段。

前端真实定义：

| 功能 | 方法 | URL | 权限 |
| --- | --- | --- | --- |
| 查询当前用户配置 | GET | `/webMims/screen/userSplit?username={username}` | `810` |
| 新增或更新当前用户配置 | POST | `/webMims/screen/userSplit` | `810` |

## 2. 为什么没有 PUT 和 DELETE

前端文件 `webconfigurationproject-main/src/api/two-screen/two-screen.ts` 只定义 GET 和 POST：

- GET 返回当前用户名下的配置列表；
- POST 对当前用户执行新增或更新，即 upsert。

页面没有删除个人布局或创建多条布局的操作。为了严格配合前端，本次没有虚构 PUT、DELETE。

## 3. 前端请求和响应契约

查询：

```http
GET /webMims/screen/userSplit?username=admin
token: <JWT>
```

成功响应：

```json
{
  "total": 1,
  "userSplitList": [
    {
      "uuid": "285665c1-bf0c-4a6a-ab00-0203984e4e43",
      "username": "admin",
      "splitType": 12
    }
  ]
}
```

没有个人配置时返回：

```json
{
  "total": 0,
  "userSplitList": []
}
```

保存：

```http
POST /webMims/screen/userSplit
Content-Type: application/json
token: <JWT>

{
  "username": "admin",
  "splitType": 22
}
```

成功：

```json
{"uuid":"285665c1-bf0c-4a6a-ab00-0203984e4e43"}
```

响应不增加 `{code,data}` 包装。首次新增返回新生成的 UUID，更新返回原配置 UUID，与在用网站的响应一致。

## 4. 独立 MVC 结构

本接口使用独立包 `internal/usersplit`，没有与全局 `videosplit` 或其他页面混写。

### 4.1 Model

| 文件 | 内容 |
| --- | --- |
| `internal/usersplit/model_config.go` | 用户分屏响应模型 `Config` |
| `internal/usersplit/model_request.go` | 保存模型 `SaveInput` |
| `internal/usersplit/errors.go` | 参数、越权、用户不存在、多条配置等错误 |

### 4.2 Repository

文件：`internal/usersplit/repository.go`

| 方法 | 单一职责 |
| --- | --- |
| `NewRepository` | 初始化数据访问层 |
| `UsernameByUserID` | 通过 JWT userId 查询真实 username |
| `ListByUsername` | 查询用户名下的唯一配置 |
| `UpsertByUsername` | 事务内新增或更新用户配置，返回 UUID，并保证窗口上限容纳完整布局 |
| `newUUID` | 生成 UUID v4 |

Repository 只处理 `bss_user`、`bss_user_split` SQL，不依赖 Gin。

### 4.3 Logic

文件：`internal/usersplit/logic.go`

| 方法 | 单一职责 |
| --- | --- |
| `NewLogic` | 初始化业务层 |
| `ListCurrentUser` | 查询前校验 username 归属 |
| `SaveCurrentUser` | 保存前校验归属和编码 |
| `ensureOwnUsername` | 防止跨用户读取和覆盖 |
| `validSplitType` | 校验前端能够解析的分屏编码 |

### 4.4 Handler

| 文件 | Gin 方法 |
| --- | --- |
| `handler_list.go` | `List` |
| `handler_save.go` | `Save` |
| `handler.go` | 初始化、超时、错误映射、操作者提取 |

### 4.5 路由和启动

| 文件 | 修改 |
| --- | --- |
| `internal/router/router.go` | 注册 GET、POST，并统一挂载权限 `810` |
| `cmd/server/main.go` | 初始化 Repository、Logic、Handler 和 RBAC |

## 5. 中文方法注释和 Gin 注释

`internal/usersplit` 中每个方法都有中文职责注释，包括所有私有方法：

- `ensureOwnUsername`；
- `validSplitType`；
- `requestContext`；
- `writeError`；
- `operator`；
- `newUUID`。

两个 Gin Handler 还包含：

```text
@Summary
@Tags
@Param
@Success
@Failure
@Router
```

`router.go` 的每条路由也有中文方法、路径和用途注释。

## 6. 数据库字段对应

表：`webmimsdb.bss_user_split`。

| 前端字段 | 数据库字段 | 说明 |
| --- | --- | --- |
| `uuid` | `uuid` | 主键；首次保存时后端生成 |
| `username` | `username` | 与 `bss_user.username` 进行身份归属校验 |
| `splitType` | `splitType` | 行列分屏编码 |

数据库没有外键。后端不会只相信请求里的 username，而是通过 JWT 的 `sub=userId` 查询 `bss_user.username`，两者必须完全相同。

## 7. Upsert 行为

POST 保存时：

1. 校验 token 和权限 `810`；
2. 通过 JWT userId 查询当前真实 username；
3. 请求 username 必须等于当前用户名；
4. 校验 splitType；
5. 事务内锁定当前用户名的配置；
6. 0 条时生成 UUID 并 INSERT；
7. 1 条时 UPDATE splitType；
8. 多条时返回 HTTP 409，不猜测更新哪条。

## 8. 跨用户越权保护

以下调用即使 token 有权限 `810` 也会被拒绝：

```text
当前登录用户 = userA
GET username=userB
```

或：

```json
{
  "username": "userB",
  "splitType": 22
}
```

返回 HTTP 403：

```json
{"msg":"不能访问其他用户的分屏配置"}
```

这样用户不能通过修改 URL 或 JSON 覆盖 admin 等其他用户的布局。

## 9. 分屏编码规则

前端输入框允许 1～9 行、1～9 列，保存方式为：

```text
splitType = Number(`${rows}${cols}`)
```

示例：

| 布局 | 保存值 |
| --- | ---: |
| 2×2 | 22 |
| 3×2 | 32 |
| 4×3 | 43 |
| 9×9 | 99 |

为兼容已有旧值，后端同时接受 `4`、`6`、`12`。其他值要求为 11～99，并且十位、个位都在 1～9。

## 10. RBAC

GET 和 POST 都要求监控大屏权限 `810`。

| 场景 | 状态码 |
| --- | --- |
| token 缺失、失效、伪造或用户不存在 | 418 |
| 没有权限 `810` | 403 |
| 有 `810` 但访问其他 username | 403 |
| splitType 无效 | 400 |
| 同一用户名存在多条配置 | 409 |

## 11. zap 日志

两个接口全部记录全局 HTTP 日志：方法、路径、查询参数、状态码、响应大小、IP、请求 ID 和耗时。

业务日志记录：

- 查询操作者 userId、username 和返回数量；
- 保存操作者 userId、username、splitType；
- 参数错误；
- 跨用户访问；
- 用户不存在；
- 多条用户配置；
- 数据库错误和 RBAC 拒绝。

日志不记录完整 token。

## 12. 数据真实性审计

审计时间：2026-08-22。

### 12.1 当前真实数据

`bss_user_split` 当前只有 1 条真实记录：

| 字段 | 真实值 | 是否伪造 |
| --- | --- | --- |
| `uuid` | `285665c1-bf0c-4a6a-ab00-0203984e4e43` | 否 |
| `username` | `admin` | 否 |
| `splitType` | 77 | 否 |

admin 当前配置为 77，即用户实际选择的 7×7。本次修复用相同值执行更新，没有改变其个人布局编码。

数据库还有一个用户名为“额我热温热”的用户，但没有 `bss_user_split` 配置。该用户查询自己的配置时会得到 `total=0` 和空数组。

### 12.2 临时伪造数据

为了验证“没有配置时首次保存”的 INSERT 路径，本次临时创建了：

- 用户名 `codex_split_user_<时间戳>`；
- 一个权限只有 `810` 的临时角色；
- 一条该用户的 `splitType=22` 分屏配置。

这些数据不是产品真实数据。验证结束后已按临时 username 精确删除分屏记录，并删除临时用户和角色。最终临时分屏剩余数量为 0。

文档中 userA、userB、22、32、43 等除明确标注真实值外，均是协议示例。

### 12.3 写死规则和真实编码歧义

#### 后端固定规则

| 固定内容 | 原因 |
| --- | --- |
| 权限 `810` | 该功能位于监控大屏 |
| 只能访问当前 JWT 用户 | 防止跨用户越权 |
| 用户配置最多一条 | 播放器只读取 `userSplitList[0]` |
| 接受 1～9 行、1～9 列 | 对应前端输入框限制 |
| 兼容 `4`、`6`、`12` | 前端保留旧编码映射 |
| 成功响应配置 UUID | 与在用网站和前端对象响应一致 |

#### 前端固定映射

前端 `parseVideoSplitType` 写死：

```text
4  → 2×2
6  → 3×2
12 → 4×3
其他两位值 → 十位为行、个位为列
无效值 → 2×2
```

#### `12` 的歧义

这是当前真实协议缺陷：

- 旧规则把 `12` 解释为 4×3；
- 新输入框把 1 行×2 列也保存为数字 `12`；
- 后端收到 `12` 时无法判断用户想要 4×3 还是 1×2；
- 当前 admin 的真实值就是 `12`，前端会显示为 4×3。

本次后端保持现有前端行为，没有擅自把 12 改成 43。后续彻底解决需要前端和数据协议共同迁移，例如统一只保存两位行列编码并将旧 12 迁移为 43。

### 12.4 当前缺少的数据和能力

1. `bss_user_split.username` 没有数据库唯一约束；当前由 Logic/Repository 检测多条并返回 409。
2. `username` 没有到 `bss_user.username` 的外键，删除用户不会自动删除分屏配置。
3. 没有创建时间、修改时间、创建人、修改人。
4. 没有版本、审计和回滚。
5. 没有 DELETE 接口和前端“恢复全局默认”按钮。
6. 没有显式的 rows、columns 字段，只靠一个整数编码。
7. 旧值 4、6、12 与新两位编码并存，协议不统一。
8. PTZ 组件没有个人配置时直接回退 2×2；Player 组件没有个人配置时会继续回退全局 `videoSplitType`，两个组件的回退行为不完全一致。

本次遵守“不修改数据库字段”和“不修改前端”的要求，没有擅自修表或改变编码协议。

## 13. 本地验证结果

- `gofmt`：通过；
- `go test ./...`：通过；
- `go vet ./...`：通过；
- Gin 成功注册 GET、POST 两条路由；
- 通过 `http://localhost:8080/webMims/screen/userSplit?username=admin` 代理验证；
- admin 查询返回 `total=1`、`splitType=77`；
- admin 用相同真实值保存成功，最终仍为 77，并返回真实 UUID；
- 新用户首次查询返回 `total=0`；
- 新用户首次 POST 后返回 `total=1`、`splitType=22`；
- 跨用户 GET 返回 HTTP 403；
- 跨用户 POST 返回 HTTP 403；
- 非法 `splitType=10` 返回 HTTP 400；
- 不带 token 返回 HTTP 418；
- 临时分屏、用户和角色全部清理，剩余测试数据 0。

## 14. 2026-08-22：UUID 响应和 7×7 显示修复

### 14.1 问题原因

admin 在数据库中的个人配置已经正确保存为 `splitType=77`，即 7 行×7 列；问题不在编码解析。播放器先从 `/screen/videoSplit` 读取 `maxVideoNum` 创建播放器位置，再读取个人布局并使用 7×7 CSS 排列这些位置。

修复前全局 `maxVideoNum=16`，因此前端最多创建 16 个位置。即使 `77` 正确解析为 7×7，也不可能形成完整 49 个窗口，这就是横向数量正确、纵向数量不足的原因。

### 14.2 后端修改

- `Repository.UpsertByUsername` 改为返回最终配置 UUID；
- `Logic.SaveCurrentUser` 把该 UUID 返回给 Handler；
- `Handler.Save` 成功响应改为 `{"uuid":"..."}`；
- 保存布局时计算完整窗口数，普通两位编码为 `rows × columns`；
- 在同一个事务中把 `maxVideoNum` 提升到至少为布局窗口数；
- 只向上扩容，不因用户以后选择小布局而缩小全局窗口上限；
- 用户配置和窗口上限任一保存失败时，整笔事务回滚；
- zap 日志增加 `uuid` 和 `required_video_num`。

### 14.3 实际验证结果

通过 `http://localhost:8080` 前端代理保存 admin 的真实 `splitType=77`，POST 返回：

```json
{"uuid":"285665c1-bf0c-4a6a-ab00-0203984e4e43"}
```

随后 GET `/screen/userSplit?username=admin` 返回 `splitType=77`；GET `/screen/videoSplit` 返回 `maxVideoNum=49`。配置 UUID 未变化，全局最大窗口数由 16 更新为 49，正好容纳 7×7。

本次没有创建伪用户或伪分屏记录，没有修改前端，也没有修改数据库字段。`maxVideoNum=49` 是根据 admin 当前真实 7×7 配置计算并持久化的真实值，不是接口写死值。
