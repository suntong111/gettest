package screentitle

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
)

// Repository 只负责 s_mims_screen_title 表的数据访问。
type Repository struct{ db *sql.DB }

// NewRepository 创建大屏标题的数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// ListTitles 查询全部标题配置，保持数据库稳定顺序返回给 Logic。
func (r *Repository) ListTitles(ctx context.Context) ([]Title, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(screenType,''),COALESCE(content,'')
FROM s_mims_screen_title ORDER BY uuid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Title, 0)
	for rows.Next() {
		var item Title
		if err := rows.Scan(&item.UUID, &item.ScreenType, &item.Content); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// CreateTitle 生成 UUID 并写入一条新的标题配置。
func (r *Repository) CreateTitle(ctx context.Context, input CreateInput) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO s_mims_screen_title(uuid,screenType,content) VALUES(?,?,?)`, newUUID(), input.ScreenType, input.Content)
	return err
}

// UpdateTitle 只更新可编辑内容，screenType 作为大屏匹配键不允许被表单意外改名。
func (r *Repository) UpdateTitle(ctx context.Context, input UpdateInput) error {
	result, err := r.db.ExecContext(ctx, `UPDATE s_mims_screen_title SET content=? WHERE uuid=?`, input.Content, input.UUID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var count int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_title WHERE uuid=?`, input.UUID).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

// DeleteTitle 按 UUID 精确删除一条标题配置。
func (r *Repository) DeleteTitle(ctx context.Context, uuid string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM s_mims_screen_title WHERE uuid=?`, uuid)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

// newUUID 生成符合 RFC 4122 版本 4 格式的标题主键。
func newUUID() string {
	value := make([]byte, 16)
	_, _ = rand.Read(value)
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}
