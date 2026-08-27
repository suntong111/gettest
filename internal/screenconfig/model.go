package screenconfig

import "encoding/json"

// FileQuery 是前端通过查询字符串提交的区域编号。
type FileQuery struct {
	FileName string `form:"fileName" binding:"required"`
}

// PageDocument 描述前端组态编辑器保存的可扩展 JSON 文档。
// 使用 RawMessage 保留组件配置中的未知字段，避免后端改写前端数据。
type PageDocument struct {
	Title               string          `json:"title"`
	SubTitle            string          `json:"subTitle"`
	Elements            json.RawMessage `json:"elements"`
	DisableDragZoom     *bool           `json:"disableDragZoom,omitempty"`
	CameraAlarmAutoPlay *bool           `json:"cameraAlarmAutoPlay,omitempty"`
	CommonStyle         json.RawMessage `json:"commonStyle"`
}

// PlaceConfigRef 是 bss_place 与组态文件之间的真实关联。
type PlaceConfigRef struct {
	PlaceID    string
	PlaceName  string
	ConfigFile *string
}
