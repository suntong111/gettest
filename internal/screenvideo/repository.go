package screenvideo

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
)

// Repository 只负责 s_mims_screen_video 和设备存在性的数据访问。
type Repository struct{ db *sql.DB }

// NewRepository 创建大屏视频数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// ListVideos 按 screenType 分页查询窗口配置，并把旧 NULL 值标准化为空字符串。
func (r *Repository) ListVideos(ctx context.Context, filter ListFilter) (int, []Video, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_video WHERE COALESCE(screenType,'')=?`, filter.ScreenType).Scan(&total); err != nil {
		return 0, nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(deviceUuid,''),COALESCE(channelId,0),COALESCE(subType,''),COALESCE(screenType,'')
FROM s_mims_screen_video WHERE COALESCE(screenType,'')=? ORDER BY channelId,uuid LIMIT ? OFFSET ?`, filter.ScreenType, filter.PageSize, (filter.Page-1)*filter.PageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	items := make([]Video, 0, filter.PageSize)
	for rows.Next() {
		var item Video
		if err := rows.Scan(&item.UUID, &item.DeviceUUID, &item.ChannelID, &item.SubType, &item.ScreenType); err != nil {
			return 0, nil, err
		}
		items = append(items, item)
	}
	return total, items, rows.Err()
}

// FindVideo 查询指定 UUID 的现有配置。
func (r *Repository) FindVideo(ctx context.Context, uuid string) (Video, error) {
	var item Video
	err := r.db.QueryRowContext(ctx, `SELECT uuid,COALESCE(deviceUuid,''),COALESCE(channelId,0),COALESCE(subType,''),COALESCE(screenType,'') FROM s_mims_screen_video WHERE uuid=?`, uuid).Scan(&item.UUID, &item.DeviceUUID, &item.ChannelID, &item.SubType, &item.ScreenType)
	if errors.Is(err, sql.ErrNoRows) {
		return Video{}, ErrNotFound
	}
	return item, err
}

// DeviceExists 判断 deviceUuid 是否来自真实设备表。
func (r *Repository) DeviceExists(ctx context.Context, deviceUUID string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_device WHERE uuid=?`, deviceUUID).Scan(&count)
	return count > 0, err
}

// ChannelOccupied 判断相同 screenType 和 channelId 是否已被其他记录使用。
func (r *Repository) ChannelOccupied(ctx context.Context, screenType string, channelID int, excludedUUID string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_video WHERE COALESCE(screenType,'')=? AND channelId=? AND uuid<>?`, screenType, channelID, excludedUUID).Scan(&count)
	return count > 0, err
}

// CreateVideo 新增一条窗口配置并返回生成的 UUID。
func (r *Repository) CreateVideo(ctx context.Context, input CreateInput) (string, error) {
	uuid := newUUID()
	_, err := r.db.ExecContext(ctx, `INSERT INTO s_mims_screen_video(uuid,channelId,deviceUuid,subType,screenType) VALUES(?,?,?,?,?)`, uuid, input.ChannelID, input.DeviceUUID, input.SubType, input.ScreenType)
	return uuid, err
}

// UpdateVideo 更新指定 UUID 的窗口配置。
func (r *Repository) UpdateVideo(ctx context.Context, input UpdateInput) error {
	result, err := r.db.ExecContext(ctx, `UPDATE s_mims_screen_video SET channelId=?,deviceUuid=?,subType=?,screenType=? WHERE uuid=?`, input.ChannelID, input.DeviceUUID, input.SubType, input.ScreenType, input.UUID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}

// DeleteVideo 删除指定 UUID 的窗口配置。
func (r *Repository) DeleteVideo(ctx context.Context, uuid string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM s_mims_screen_video WHERE uuid=?`, uuid)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}

// ReplaceVideos 在事务中替换一个 screenType 的全部配置，空列表即一键停止。
func (r *Repository) ReplaceVideos(ctx context.Context, input BatchInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM s_mims_screen_video WHERE COALESCE(screenType,'')=?`, input.ScreenType); err != nil {
		return err
	}
	for _, item := range input.ScreenVideoList {
		if _, err := tx.ExecContext(ctx, `INSERT INTO s_mims_screen_video(uuid,channelId,deviceUuid,subType,screenType) VALUES(?,?,?,?,?)`, newUUID(), item.ChannelID, item.DeviceUUID, input.SubType, input.ScreenType); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// newUUID 生成符合 RFC 4122 版本 4 格式的视频窗口主键。
func newUUID() string {
	value := make([]byte, 16)
	_, _ = rand.Read(value)
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}
