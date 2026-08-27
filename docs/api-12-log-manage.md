# API-12：日志管理查询、导出、RBAC和真实审计采集

## 1. 开发范围

页面：`http://localhost:8080/#/main/logManage`

本次没有修改任何Vue前端文件，也没有修改数据库表或字段。前端页面明确关闭新增按钮、没有编辑或删除列，因此实际功能不是完整的人工CRUD，而是：

| 功能 | 方法 | URL | 权限 |
| --- | --- | --- | --- |
| 分页筛选日志 | GET | `/webMims/syslog` | `700` |
| 按筛选条件导出 | GET | `/webMims/syslogExport` | `700` |
| 自动采集业务请求 | Gin中间件 | 除日志查询自身和健康检查外 | 随业务接口执行 |

没有虚构前端不会调用的POST、PUT、DELETE日志接口。日志由系统审计中间件自动生成，用户不能在页面上篡改或删除审计记录。

## 2. 前端契约

前端请求文件：`webconfigurationproject-main/src/api/main/log-manage/log-manage.ts`。

查询参数：

```text
page
pageSize
username
startDate（YYYY-MM-DD）
endDate（YYYY-MM-DD）
```

列表响应必须使用前端现有的 `list`，不能改成 `syslogList`：

```json
{
  "total": 1,
  "list": [
    {
      "id": 11,
      "userName": "admin",
      "ip": "127.0.0.1",
      "operation": "企业信息设置",
      "method": "GET",
      "creatTime": "2026-08-22 13:51:03",
      "status": "success",
      "params": ""
    }
  ]
}
```

前端表格字段拼写是 `creatTime`，缺少字母e。数据库仍是 `createTime`，后端Model通过JSON标签兼容前端，没有修改前端。

## 3. 独立MVC结构

新增目录：`internal/logmanage`

| 层 | 文件 | 职责 |
| --- | --- | --- |
| Model | `model_log.go` | 日志列表响应模型 |
| Model | `model_request.go` | 查询筛选和审计写入模型 |
| Model | `errors.go` | 日志参数错误 |
| Repository | `repository.go` | `sys_log`分页、导出、写入和用户名关联 |
| Logic | `logic.go` | 默认分页、日期格式、日期顺序校验 |
| Logic | `logic_export.go` | 生成真实XLSX文件 |
| Controller | `handler_list.go` | 独立日志列表方法 |
| Controller | `handler_export.go` | 独立日志导出方法 |
| Controller公共部分 | `handler.go` | 超时、错误映射、操作者读取 |
| Audit | `audit.go` | Gin真实请求审计采集 |

路由和装配：

- `internal/router/router.go`
- `cmd/server/main.go`

每个公开和私有方法都有中文注释；两个Gin Handler均有`@Summary`、`@Tags`、参数、响应、失败状态和`@Router`注释；路由也有中文用途说明。

## 4. 数据库字段对应

数据库表：`sys_log`，本次开发前表结构已经存在，没有建表或改字段。

| 数据库字段 | JSON字段 | 来源 |
| --- | --- | --- |
| `id int` | `id` | 数据库自增主键 |
| `username varchar(64)` | `userName` | JWT userId关联`bss_user.username`；登录请求从Basic认证只提取用户名 |
| `operation varchar(64)` | `operation` | 根据HTTP路径转换为中文操作名，未知路径保留“方法+路径” |
| `method varchar(64)` | `method` | HTTP GET/POST/PUT/DELETE |
| `params varchar(1024)` | `params` | 只保存URL查询参数，最长1024字节 |
| `createTime datetime` | `creatTime` | 数据库`NOW()`，返回格式为年月日时分秒 |
| `ip varchar(64)` | `ip` | Gin `ClientIP()` |
| `status varchar(64)` | `status` | HTTP 2xx/3xx为`success`，4xx/5xx为`fail` |

审计不保存JSON请求体，因此不会把登录密码、设备密码、token、企业内容等敏感或大段数据写入日志。

## 5. GET `/webMims/syslog`

示例：

```http
GET /webMims/syslog?page=1&pageSize=10&username=admin&startDate=2026-08-22&endDate=2026-08-22
token: {登录token}
```

规则：

- 默认`page=1`、`pageSize=10`；
- 最大`pageSize=1000`；
- username使用模糊匹配；
- 开始日期包含当天00:00:00；
- 结束日期包含当天全天；
- 开始日期晚于结束日期返回HTTP 400；
- 按`createTime DESC,id DESC`排序；
- 空结果返回`list: []`，不会返回null。

## 6. GET `/webMims/syslogExport`

导出沿用当前页面的username、startDate、endDate筛选，但忽略分页，导出全部匹配记录。

返回类型：

```text
application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
```

文件名：

```text
system-log-YYYYMMDDHHmmss.xlsx
```

Excel列为：操作员、IP、操作名称、日志类型、操作时间、状态、参数。文件由后端生成标准XLSX二进制，不是CSV伪装。

## 7. 真实审计采集

新增全局Gin审计中间件，在业务Handler和RBAC执行完成后读取最终HTTP状态并写入`sys_log`。

明确排除：

- `/health`：健康检查噪声；
- `/webMims/syslog`：避免查看日志又新增日志；
- `/webMims/syslogExport`：避免导出日志又改变导出结果。

已映射的中文操作包括用户/角色/区域管理、报警管理、视频点播、标题、视频配置、个人分屏、机头机尾、定位开关、企业信息、广播文件等。未映射的新接口不会丢失，operation保存为例如`GET /unknown/path`。

登录接口在RBAC之前执行，因此中间件从HTTP Basic认证中只提取用户名；密码不会进入模型、数据库或zap日志。

## 8. RBAC和zap日志

- 列表和导出均要求权限`700`（数据库/菜单现有“日志查询”权限）；
- 缺少、过期或伪造token返回HTTP 418；
- 有效用户没有700返回HTTP 403；
- 列表业务日志记录操作者、筛选条件、total和returned；
- 导出业务日志记录操作者、导出条数和文件字节数；
- 审计写库失败记录Error，但不会让原业务请求失败；
- 全局请求日志继续输出方法、路径、状态、耗时和客户端IP。

## 9. 真实数据、伪造数据和写死规则

### 开发前真实状态

`sys_log`表存在，但开发前查询为0条。因此数据库没有可以恢复的历史日志。后端没有伪造过去的操作员、IP、操作或时间。

### 开发后真实数据

新版服务启动后，联调过程中的真实登录和admin查询企业信息请求已经进入`sys_log`。其中：

- admin访问企业信息：操作员admin、GET、IP 127.0.0.1、status success；
- 初版中间件采集的一条登录记录操作员为空；发现后已补充Basic用户名提取。该空用户名记录是当时真实请求的历史审计，不是伪造数据，也没有擅自删除。

日志会随着真实使用持续增加，所以文档不写死最终total或id。

### 固定规则

| 固定内容 | 原因 |
| --- | --- |
| 权限700 | 前端菜单现有权限编号 |
| success/fail | 项目现有日志状态常量 |
| 默认分页1/10 | CRUD公共组件默认值 |
| pageSize最大1000 | 防止无界分页查询 |
| 参数最大1024字节 | 数据库字段长度 |
| 排除日志接口自身 | 防止递归噪声和结果漂移 |
| 中文操作名映射 | 让页面“操作名称”可读 |

## 10. 当前缺失的数据和能力

1. 开发前`sys_log`为空，过去发生的请求无法补录。
2. 表中没有userId、requestId、耗时、响应状态码、模块、资源ID和错误详情字段。
3. status只能保存success/fail，无法精确恢复HTTP 400、403、500等状态码。
4. 为保护敏感数据，本次不保存请求JSON body，因此不能从日志重放修改内容。
5. 登录失败时可以记录Basic用户名，但数据库没有失败原因字段。
6. 数据库没有日志保留周期、归档表和自动清理策略。
7. 数据库没有不可篡改签名；管理员直接操作数据库仍可更改日志。
8. 前端没有日志详情弹窗，status和params虽然返回，但当前表格不展示。
9. 前端没有删除功能，本次也没有提供删除审计日志接口。

## 11. 实际验证结果

- `gofmt`通过；
- `go test ./...`通过；
- Gin成功注册GET列表和GET导出；
- 通过`http://localhost:8080`前端代理验证；
- 实际业务GET请求成功写入`sys_log`；
- 列表返回`{total,list}`，字段完全匹配前端；
- username=admin筛选正确；
- 同一天startDate/endDate闭区间筛选正确；
- 开始日期晚于结束日期返回HTTP 400；
- 无token返回HTTP 418；
- 导出返回HTTP 200、正确Content-Type、附件文件名和非空XLSX；
- 日志查询和导出自身没有产生递归审计记录；
- 最终版本重新登录后，最新“用户登录”记录的`userName`已正确为admin；
- 前端文件未修改；
- 数据库字段未修改；
- 没有制造伪历史日志。
