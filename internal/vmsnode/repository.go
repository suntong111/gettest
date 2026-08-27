package vmsnode

import (
	"context"
	"database/sql"
	"fmt"
)

// Repository 负责从独立VMS节点表读取设备管理下拉数据。
type Repository struct{ db *sql.DB }

// NewRepository 创建VMS节点数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// ListVideoNodes 查询数据库中全部视频VMS地址并按地址稳定排序。
func (r *Repository) ListVideoNodes(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT vmsUrl FROM s_mims_vms_node ORDER BY vmsUrl`)
	if err != nil {
		return nil, fmt.Errorf("query vms nodes: %w", err)
	}
	defer rows.Close()
	result := make([]string, 0)
	for rows.Next() {
		var endpoint string
		if err := rows.Scan(&endpoint); err != nil {
			return nil, fmt.Errorf("scan vms node: %w", err)
		}
		result = append(result, endpoint)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vms nodes: %w", err)
	}
	return result, nil
}
