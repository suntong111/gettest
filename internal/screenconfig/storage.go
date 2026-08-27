package screenconfig

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Storage 负责本地组态 JSON 文件的读取与写入。
type Storage struct{ directory string }

// NewStorage 创建以指定目录为根目录的组态文件存储层。
func NewStorage(directory string) *Storage { return &Storage{directory: directory} }

// Read 按数据库保存的安全文件名读取真实 JSON 内容。
func (s *Storage) Read(fileName string) ([]byte, error) {
	path, err := s.safePath(fileName)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrConfigNotFound
	}
	return data, err
}

// Write 保存页面 JSON；同一目录临时文件可避免写入半截内容。
func (s *Storage) Write(fileName string, data []byte) error {
	path, err := s.safePath(fileName)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.directory, 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(s.directory, ".screen-config-*.tmp")
	if err != nil {
		return err
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	// Windows 不允许 Rename 覆盖已有文件，因此先移除旧目标；临时文件仍保证内容完整。
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(temporaryName, path)
}

// safePath 拒绝目录穿越，只允许数据库存储纯文件名。
func (s *Storage) safePath(fileName string) (string, error) {
	trimmed := strings.TrimSpace(fileName)
	if trimmed == "" || filepath.Base(trimmed) != trimmed || strings.ContainsAny(trimmed, `/\\`) {
		return "", ErrInvalidFileName
	}
	return filepath.Join(s.directory, trimmed), nil
}
