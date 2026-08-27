package screentitle

import (
	"context"
	"strings"
	"unicode/utf8"
)

// Logic 负责大屏标题的校验、旧数据兼容和 CRUD 业务规则。
type Logic struct{ repo *Repository }

// NewLogic 创建大屏标题业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo} }

// ListTitles 查询标题，并把数据库旧的 uXXXX 文本转换为正常 UTF-8 中文。
func (l *Logic) ListTitles(ctx context.Context) ([]Title, error) {
	items, err := l.repo.ListTitles(ctx)
	if err != nil {
		return nil, err
	}
	for index := range items {
		items[index].ScreenType = decodeLegacyUnicode(items[index].ScreenType)
		items[index].Content = decodeLegacyUnicode(items[index].Content)
	}
	return items, nil
}

// CreateTitle 校验标题类型唯一性后新增一条配置。
func (l *Logic) CreateTitle(ctx context.Context, input CreateInput) error {
	input.ScreenType = strings.TrimSpace(input.ScreenType)
	input.Content = strings.TrimSpace(input.Content)
	if !validTitle(input.ScreenType, input.Content) {
		return ErrInvalidParameter
	}
	items, err := l.ListTitles(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ScreenType == input.ScreenType {
			return ErrDuplicate
		}
	}
	return l.repo.CreateTitle(ctx, input)
}

// UpdateTitle 校验 UUID、类型和内容后更新指定标题的内容。
func (l *Logic) UpdateTitle(ctx context.Context, input UpdateInput) error {
	input.UUID = strings.TrimSpace(input.UUID)
	input.ScreenType = strings.TrimSpace(input.ScreenType)
	input.Content = strings.TrimSpace(input.Content)
	if input.UUID == "" || !validTitle(input.ScreenType, input.Content) {
		return ErrInvalidParameter
	}
	items, err := l.ListTitles(ctx)
	if err != nil {
		return err
	}
	found := false
	for _, item := range items {
		if item.UUID == input.UUID {
			found = true
			if item.ScreenType != input.ScreenType {
				return ErrInvalidParameter
			}
			break
		}
	}
	if !found {
		return ErrNotFound
	}
	return l.repo.UpdateTitle(ctx, input)
}

// DeleteTitle 校验 UUID 后删除一条标题配置。
func (l *Logic) DeleteTitle(ctx context.Context, uuid string) error {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" {
		return ErrInvalidParameter
	}
	return l.repo.DeleteTitle(ctx, uuid)
}

// validTitle 按现有数据库 varchar 长度校验标题类型和内容。
func validTitle(screenType, content string) bool {
	return screenType != "" && content != "" && utf8.RuneCountInString(screenType) <= 64 && utf8.RuneCountInString(content) <= 256
}
