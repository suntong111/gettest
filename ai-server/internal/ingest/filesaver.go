package ingest

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
)

// FileImageSaver 将 base64 图片写入本地 photos 目录。
type FileImageSaver struct {
	Dir string
}

// Save 将 base64 数据（可带 data:image/...;base64, 前缀）解码后写入 Dir/name。
func (s *FileImageSaver) Save(base64Data, name string) (string, error) {
	if s.Dir == "" {
		return "", fmt.Errorf("未配置图片目录")
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return "", err
	}
	b64 := stripDataURI(base64Data)
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		// 退化为原始数据写入，便于排查
		data = []byte(base64Data)
	}
	path := filepath.Join(s.Dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return name, nil
}

// stripDataURI 去除 "data:image/jpeg;base64," 之类前缀，仅保留纯 base64 部分。
func stripDataURI(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			return s[i+1:]
		}
	}
	return s
}
