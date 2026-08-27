package logmanage

// Log 表示前端日志表格需要的一条真实审计日志。
type Log struct {
	ID        int    `json:"id"`
	UserName  string `json:"userName"`
	IP        string `json:"ip"`
	Operation string `json:"operation"`
	Method    string `json:"method"`
	CreatTime string `json:"creatTime"`
	Status    string `json:"status"`
	Params    string `json:"params"`
}
