package usersplit

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
)

// Repository 负责用户分屏数据访问，并保证全局最大窗口数能够容纳用户布局。
type Repository struct{ db *sql.DB }

// NewRepository 创建用户分屏数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// UsernameByUserID 查询 JWT 当前 userId 对应的真实用户名。
func (r *Repository) UsernameByUserID(ctx context.Context, userID string) (string, error) {
	var username string
	err := r.db.QueryRowContext(ctx, `SELECT username FROM bss_user WHERE userId=?`, userID).Scan(&username)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrUserNotFound
	}
	return username, err
}

// ListByUsername 查询指定用户名的分屏配置，并检查应用层单例约束。
func (r *Repository) ListByUsername(ctx context.Context, username string) ([]Config, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(username,''),splitType
FROM bss_user_split WHERE username=? ORDER BY uuid`, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Config, 0, 1)
	for rows.Next() {
		var item Config
		if err := rows.Scan(&item.UUID, &item.Username, &item.SplitType); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) > 1 {
		return nil, ErrMultipleConfigs
	}
	return items, nil
}

// UpsertByUsername 为没有配置的用户新增、为已有配置更新，并返回最终配置 UUID。
func (r *Repository) UpsertByUsername(ctx context.Context, input SaveInput, requiredVideoNum int) (string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT uuid FROM bss_user_split WHERE username=? FOR UPDATE`, input.Username)
	if err != nil {
		return "", err
	}
	uuids := make([]string, 0, 1)
	for rows.Next() {
		var uuid string
		if err := rows.Scan(&uuid); err != nil {
			rows.Close()
			return "", err
		}
		uuids = append(uuids, uuid)
	}
	if err := rows.Close(); err != nil {
		return "", err
	}
	if len(uuids) > 1 {
		return "", ErrMultipleConfigs
	}
	var uuid string
	if len(uuids) == 0 {
		uuid = newUUID()
		_, err = tx.ExecContext(ctx, `INSERT INTO bss_user_split(uuid,username,splitType) VALUES(?,?,?)`, uuid, input.Username, input.SplitType)
	} else {
		uuid = uuids[0]
		_, err = tx.ExecContext(ctx, `UPDATE bss_user_split SET splitType=? WHERE uuid=?`, input.SplitType, uuid)
	}
	if err != nil {
		return "", err
	}
	// 用户选择 7×7 等大布局时，全局窗口上限至少要达到行×列，否则前端只会创建部分窗口。
	result, err := tx.ExecContext(ctx, `UPDATE s_mims_screen_video_split SET maxVideoNum=GREATEST(COALESCE(maxVideoNum,0),?)`, requiredVideoNum)
	if err != nil {
		return "", err
	}
	if affected, err := result.RowsAffected(); err != nil {
		return "", err
	} else if affected == 0 {
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_video_split`).Scan(&count); err != nil {
			return "", err
		}
		if count == 0 {
			return "", errors.New("video split global config not found")
		}
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return uuid, nil
}

// newUUID 生成符合 RFC 4122 版本 4 格式的用户分屏主键。
func newUUID() string {
	value := make([]byte, 16)
	_, _ = rand.Read(value)
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}
