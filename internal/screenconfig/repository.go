package screenconfig

import (
	"context"
	"database/sql"
	"errors"
)

// Repository 只负责 bss_place.configFile 关联字段的数据访问，不修改表结构。
type Repository struct{ db *sql.DB }

// NewRepository 创建组态文件数据库访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// FindPlace 查询 fileName 所指向的真实区域及其组态文件引用。
func (r *Repository) FindPlace(ctx context.Context, placeID string) (PlaceConfigRef, error) {
	var item PlaceConfigRef
	err := r.db.QueryRowContext(ctx, `SELECT placeId,COALESCE(name,''),configFile FROM bss_place WHERE placeId=?`, placeID).
		Scan(&item.PlaceID, &item.PlaceName, &item.ConfigFile)
	if errors.Is(err, sql.ErrNoRows) {
		return PlaceConfigRef{}, ErrPlaceNotFound
	}
	return item, err
}

// SaveConfigReference 把已保存的 JSON 文件名关联回现有区域记录。
func (r *Repository) SaveConfigReference(ctx context.Context, placeID, configFile string) error {
	result, err := r.db.ExecContext(ctx, `UPDATE bss_place SET configFile=? WHERE placeId=?`, configFile, placeID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var count int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bss_place WHERE placeId=?`, placeID).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return ErrPlaceNotFound
		}
	}
	return nil
}
