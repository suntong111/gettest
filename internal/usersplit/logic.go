package usersplit

import (
	"context"
	"strings"
)

// Logic 负责用户身份校验、分屏编码校验和单用户 upsert 规则。
type Logic struct{ repo *Repository }

// NewLogic 创建用户分屏业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo} }

// ListCurrentUser 校验查询用户名属于当前 JWT 用户后返回配置列表。
func (l *Logic) ListCurrentUser(ctx context.Context, userID, requestedUsername string) ([]Config, error) {
	requestedUsername = strings.TrimSpace(requestedUsername)
	if userID == "" || requestedUsername == "" {
		return nil, ErrInvalidParameter
	}
	if err := l.ensureOwnUsername(ctx, userID, requestedUsername); err != nil {
		return nil, err
	}
	return l.repo.ListByUsername(ctx, requestedUsername)
}

// SaveCurrentUser 校验用户归属和分屏编码，保存配置并返回真实 UUID。
func (l *Logic) SaveCurrentUser(ctx context.Context, userID string, input SaveInput) (string, error) {
	input.Username = strings.TrimSpace(input.Username)
	if userID == "" || input.Username == "" || !validSplitType(input.SplitType) {
		return "", ErrInvalidParameter
	}
	if err := l.ensureOwnUsername(ctx, userID, input.Username); err != nil {
		return "", err
	}
	return l.repo.UpsertByUsername(ctx, input, splitVideoNum(input.SplitType))
}

// ensureOwnUsername 防止用户通过修改查询参数读取或覆盖其他用户的布局。
func (l *Logic) ensureOwnUsername(ctx context.Context, userID, requestedUsername string) error {
	currentUsername, err := l.repo.UsernameByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if currentUsername != requestedUsername {
		return ErrForbidden
	}
	return nil
}

// validSplitType 校验分屏编码能够被现有前端解析为 1～9 行和 1～9 列。
func validSplitType(splitType int) bool {
	if splitType == 4 || splitType == 6 || splitType == 12 {
		return true
	}
	if splitType < 11 || splitType > 99 {
		return false
	}
	rows := splitType / 10
	columns := splitType % 10
	return rows >= 1 && rows <= 9 && columns >= 1 && columns <= 9
}

// splitVideoNum 把分屏编码转换为完整布局需要创建的窗口数量。
func splitVideoNum(splitType int) int {
	switch splitType {
	case 4:
		return 4
	case 6:
		return 6
	case 12:
		return 12
	default:
		return (splitType / 10) * (splitType % 10)
	}
}
