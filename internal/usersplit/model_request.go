package usersplit

// SaveInput 对应监控大屏修改分屏时实际提交的字段。
type SaveInput struct {
	Username  string `json:"username" binding:"required"`
	SplitType int    `json:"splitType" binding:"required"`
}
