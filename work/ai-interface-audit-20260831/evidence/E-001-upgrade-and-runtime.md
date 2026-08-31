# E-001

- title: 原升级包接口、当前源码与localhost运行核对
- observed_at: 2026-08-31T13:24:00+08:00
- source_type: file | command | network
- source_ref: `work/ai-interface-audit-20260831/evidence/archives/`、当前项目源码、`http://localhost:8080/`
- content_hash: 见 `docs/api-48-original-ai-zlm-nmm-interface-and-runtime-audit.md` 第3节
- artifact_path: `evidence/archives/`
- repro_command: |
    `Get-FileHash -Algorithm SHA256 <五个升级包>`
    `go test ./...`（GOCACHE指向case目录）
    `npm run build`
    使用HTTP Basic登录后调用只读GET接口及173-2 `/webMims/video`
- raw_excerpt: |
    原版VMS Swagger仅公开/live；原版VMS配置含gb28181段。
    当前173-2 /webMims/video返回200；真实兼容口19001返回200并持续输出FLV，19003可查到同名publisher。
    先前将39088错误改写为18080得到的404已判定为错误测试路径。
    六个Go模块测试通过；Vue构建成功，0错误、44警告。
- linked_workitem: n/a
- supersedes: none
