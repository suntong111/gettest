// Package usersplit 是 /webMims/screen/userSplit 独立的 MVC 模块。
package usersplit

// Config 表示一个用户自己的分屏布局配置。
type Config struct {
	UUID      string `json:"uuid"`
	Username  string `json:"username"`
	SplitType *int   `json:"splitType"`
}
