package screenvideo

// ListFilter 是大屏视频列表的分页和大屏类型筛选条件。
type ListFilter struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	ScreenType string `form:"screenType"`
}

// CreateInput 是新增单个视频窗口时前端提交的字段。
type CreateInput struct {
	DeviceUUID string `json:"deviceUuid" binding:"required"`
	ChannelID  int    `json:"channelId" binding:"required"`
	SubType    string `json:"subType" binding:"required"`
	ScreenType string `json:"screenType"`
}

// UpdateInput 是修改单个视频窗口时前端提交的字段。
type UpdateInput struct {
	UUID       string `json:"uuid" binding:"required"`
	DeviceUUID string `json:"deviceUuid" binding:"required"`
	ChannelID  int    `json:"channelId" binding:"required"`
	SubType    string `json:"subType" binding:"required"`
	ScreenType string `json:"screenType"`
}

// BatchItem 是一键配置中的一条设备与通道绑定。
type BatchItem struct {
	DeviceUUID string `json:"deviceUuid" binding:"required"`
	ChannelID  int    `json:"channelId" binding:"required"`
}

// BatchInput 是一键播放或一键停止提交的完整配置。
type BatchInput struct {
	ScreenVideoList []BatchItem `json:"screenVideoList" binding:"required"`
	SubType         string      `json:"subType" binding:"required"`
	ScreenType      string      `json:"screenType"`
}
