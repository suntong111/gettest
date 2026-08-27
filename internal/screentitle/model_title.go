// Package screentitle 是 /webMims/screen/title 独立的 MVC 模块。
package screentitle

// Title 表示前端标题设置表单和各个大屏共同使用的一条标题配置。
type Title struct {
	UUID       string `json:"uuid"`
	ScreenType string `json:"screenType"`
	Content    string `json:"content"`
}
