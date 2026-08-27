package videosplit

import "context"

// Logic 负责视频分屏单例配置的查询和保存规则。
type Logic struct{ repo *Repository }

// NewLogic 创建视频分屏配置业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo} }

// GetConfig 返回数据库真实配置，不使用代码默认值伪造缺失数据。
func (l *Logic) GetConfig(ctx context.Context) (Config, error) {
	return l.repo.GetConfig(ctx)
}

// SaveConfig 校验页面字段后，读取唯一配置 UUID 并执行更新。
func (l *Logic) SaveConfig(ctx context.Context, input SaveInput) error {
	if input.MaxVideoNum < 1 || input.MaxVideoNum > 10000 || input.PollInterval < 1 || input.PollInterval > 86400 {
		return ErrInvalidParameter
	}
	current, err := l.repo.GetConfig(ctx)
	if err != nil {
		return err
	}
	return l.repo.SaveConfig(ctx, current.UUID, input)
}
