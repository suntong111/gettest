package screentitle

// CreateInput 表示新增标题时前端提交的字段。
type CreateInput struct {
	ScreenType string `json:"screenType" binding:"required"`
	Content    string `json:"content" binding:"required"`
}

// UpdateInput 表示标题设置页面逐条保存时提交的字段。
type UpdateInput struct {
	UUID       string `json:"uuid" binding:"required"`
	ScreenType string `json:"screenType" binding:"required"`
	Content    string `json:"content" binding:"required"`
}
