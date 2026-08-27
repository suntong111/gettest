// Package videosplit 是 /webMims/screen/videoSplit 独立的 MVC 模块。
package videosplit

// Config 表示数据库中的全局视频分屏单例配置。
// 数字使用指针是为了保留数据库 NULL，让前端现有的空值回退逻辑生效。
type Config struct {
	UUID           string `json:"uuid"`
	MaxVideoNum    *int   `json:"maxVideoNum"`
	VideoSplitType *int   `json:"videoSplitType"`
	PollInterval   *int   `json:"pollInterval"`
}
