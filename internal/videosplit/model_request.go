package videosplit

// SaveInput 对应系统设置页面实际提交的两个可编辑字段。
// videoSplitType 不在该表单中，保存时由 Repository 保留数据库原值。
type SaveInput struct {
	MaxVideoNum  int `json:"maxVideoNum" binding:"required"`
	PollInterval int `json:"pollInterval" binding:"required"`
}
