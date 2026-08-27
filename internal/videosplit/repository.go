package videosplit

import (
	"context"
	"database/sql"
)

// Repository 只负责 s_mims_screen_video_split 表的数据访问。
type Repository struct{ db *sql.DB }

// NewRepository 创建视频分屏配置数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// GetConfig 查询唯一的全局视频分屏配置，并显式检查单例约束。
func (r *Repository) GetConfig(ctx context.Context) (Config, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_video_split`).Scan(&count); err != nil {
		return Config{}, err
	}
	if count == 0 {
		return Config{}, ErrNotFound
	}
	if count > 1 {
		return Config{}, ErrMultipleConfigs
	}
	var item Config
	if err := r.db.QueryRowContext(ctx, `SELECT uuid,maxVideoNum,videoSplitType,pollInterval
FROM s_mims_screen_video_split LIMIT 1`).Scan(&item.UUID, &item.MaxVideoNum, &item.VideoSplitType, &item.PollInterval); err != nil {
		return Config{}, err
	}
	return item, nil
}

// SaveConfig 按已确认的单例 UUID 更新页面可编辑字段，并保留 videoSplitType。
func (r *Repository) SaveConfig(ctx context.Context, uuid string, input SaveInput) error {
	result, err := r.db.ExecContext(ctx, `UPDATE s_mims_screen_video_split
SET maxVideoNum=?,pollInterval=? WHERE uuid=?`, input.MaxVideoNum, input.PollInterval, uuid)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var count int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_video_split WHERE uuid=?`, uuid).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}
