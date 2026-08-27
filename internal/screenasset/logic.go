package screenasset

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

var safeAssetName = regexp.MustCompile(`^[a-f0-9]{32}\.(jpg|png|gif)$`)

// Logic 负责图片文件头校验、随机命名、持久化及安全路径解析。
type Logic struct{ directory string }

// NewLogic 创建组态图片业务层。
func NewLogic(directory string) *Logic { return &Logic{directory: directory} }

// Save 校验真实图片内容并以不可预测名称保存，完全忽略客户端路径。
func (l *Logic) Save(header *multipart.FileHeader) (UploadResult, error) {
	if header == nil {
		return UploadResult{}, ErrMissingFile
	}
	if header.Size <= 0 {
		return UploadResult{}, ErrMissingFile
	}
	if header.Size > maxUploadSize {
		return UploadResult{}, ErrTooLarge
	}
	source, err := header.Open()
	if err != nil {
		return UploadResult{}, fmt.Errorf("打开上传图片失败: %w", err)
	}
	defer source.Close()
	first := make([]byte, 512)
	n, err := io.ReadFull(source, first)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return UploadResult{}, fmt.Errorf("读取上传图片失败: %w", err)
	}
	first = first[:n]
	mimeType := http.DetectContentType(first)
	extension := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif"}[mimeType]
	if extension == "" {
		return UploadResult{}, ErrFileType
	}
	if err := os.MkdirAll(l.directory, 0o750); err != nil {
		return UploadResult{}, fmt.Errorf("创建图片目录失败: %w", err)
	}
	name, err := randomName(extension)
	if err != nil {
		return UploadResult{}, err
	}
	temp, err := os.CreateTemp(l.directory, ".upload-*")
	if err != nil {
		return UploadResult{}, fmt.Errorf("创建临时图片失败: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0o640); err != nil {
		temp.Close()
		return UploadResult{}, err
	}
	if _, err := temp.Write(first); err != nil {
		temp.Close()
		return UploadResult{}, fmt.Errorf("保存图片头失败: %w", err)
	}
	written, err := io.Copy(temp, io.LimitReader(source, maxUploadSize+1-int64(len(first))))
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return UploadResult{}, fmt.Errorf("保存上传图片失败: %w", err)
	}
	if written+int64(len(first)) > maxUploadSize {
		return UploadResult{}, ErrTooLarge
	}
	if err := os.Rename(tempName, filepath.Join(l.directory, name)); err != nil {
		return UploadResult{}, fmt.Errorf("提交上传图片失败: %w", err)
	}
	return UploadResult{Data: "/webMims/photos/screen/" + name}, nil
}

// Resolve 只解析服务生成的随机文件名，拒绝目录穿越和任意文件读取。
func (l *Logic) Resolve(name string) (string, error) {
	if !safeAssetName.MatchString(name) {
		return "", ErrNotFound
	}
	path := filepath.Join(l.directory, name)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return path, nil
}

// randomName 生成128位随机文件名，防止覆盖和枚举原始客户端文件名。
func randomName(extension string) (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("生成图片名称失败: %w", err)
	}
	return hex.EncodeToString(value) + extension, nil
}
