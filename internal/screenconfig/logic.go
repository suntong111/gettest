package screenconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
)

var placeIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Logic 负责区域校验、页面 JSON 校验以及数据库与文件存储的协调。
type Logic struct {
	repo    *Repository
	storage *Storage
}

// NewLogic 创建组态文件业务层。
func NewLogic(repo *Repository, storage *Storage) *Logic {
	return &Logic{repo: repo, storage: storage}
}

// Get 根据区域编号读取数据库关联的真实组态文件。
func (l *Logic) Get(ctx context.Context, placeID string) ([]byte, PlaceConfigRef, error) {
	if !placeIDPattern.MatchString(placeID) {
		return nil, PlaceConfigRef{}, ErrInvalidFileName
	}
	place, err := l.repo.FindPlace(ctx, placeID)
	if err != nil {
		return nil, PlaceConfigRef{}, err
	}
	if place.ConfigFile == nil || *place.ConfigFile == "" {
		return nil, place, ErrConfigNotFound
	}
	data, err := l.storage.Read(*place.ConfigFile)
	return data, place, err
}

// Save 校验页面结构，保存 JSON 文件并更新 bss_place.configFile 引用。
func (l *Logic) Save(ctx context.Context, placeID string, data []byte) (PlaceConfigRef, string, error) {
	if !placeIDPattern.MatchString(placeID) {
		return PlaceConfigRef{}, "", ErrInvalidFileName
	}
	place, err := l.repo.FindPlace(ctx, placeID)
	if err != nil {
		return PlaceConfigRef{}, "", err
	}
	if err := validateDocument(data); err != nil {
		return PlaceConfigRef{}, "", err
	}
	fileName := placeID + ".json"
	if err := l.storage.Write(fileName, data); err != nil {
		return PlaceConfigRef{}, "", err
	}
	if err := l.repo.SaveConfigReference(ctx, placeID, fileName); err != nil {
		return PlaceConfigRef{}, "", err
	}
	return place, fileName, nil
}

// validateDocument 确认请求是对象，并包含编辑页读取时必需的 elements 数组和 commonStyle 对象。
func validateDocument(data []byte) error {
	var document PageDocument
	if !json.Valid(data) || json.Unmarshal(data, &document) != nil {
		return ErrInvalidJSON
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return ErrInvalidJSON
	}
	elementsJSON := bytes.TrimSpace(document.Elements)
	styleJSON := bytes.TrimSpace(document.CommonStyle)
	var elements []json.RawMessage
	var commonStyle map[string]json.RawMessage
	if len(elementsJSON) == 0 || elementsJSON[0] != '[' || json.Unmarshal(elementsJSON, &elements) != nil || len(styleJSON) == 0 || styleJSON[0] != '{' || json.Unmarshal(styleJSON, &commonStyle) != nil {
		return ErrInvalidJSON
	}
	return nil
}
