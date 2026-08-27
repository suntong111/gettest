// Package screenasset 实现组态编辑器图片上传和安全静态读取。
package screenasset

import "errors"

const maxUploadSize = 10 << 20

var (
	ErrMissingFile = errors.New("缺少上传文件")
	ErrTooLarge    = errors.New("图片不能超过10MB")
	ErrFileType    = errors.New("只支持JPG、PNG、GIF图片")
	ErrNotFound    = errors.New("图片不存在")
)

// UploadResult 保持旧前端 Element Upload 的 res.data 字符串契约。
type UploadResult struct {
	Data string `json:"data"`
}
