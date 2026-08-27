package logmanage

// QueryFilter 对应日志页面现有的分页、用户名和日期筛选参数。
type QueryFilter struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
	Username  string `form:"username"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
}

// AuditEntry 是 HTTP 审计中间件准备写入数据库的字段。
type AuditEntry struct {
	UserID    string
	Username  string
	Operation string
	Method    string
	Params    string
	IP        string
	Status    string
}
