package realtime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repository 只读取报警算法已经写入的真实报警表，不生成报警数据。
type Repository struct{ db *sql.DB }

// NewRepository 创建实时事件数据访问对象。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// LatestAlarmCursor 返回服务启动时数据库中的最新报警，避免重放全部历史记录。
func (r *Repository) LatestAlarmCursor(ctx context.Context) (AlarmCursor, error) {
	var cursor AlarmCursor
	err := r.db.QueryRowContext(ctx, `SELECT createTime,uuid FROM s_mims_task_data
ORDER BY createTime DESC,uuid DESC LIMIT 1`).Scan(&cursor.CreateTime, &cursor.UUID)
	if errors.Is(err, sql.ErrNoRows) {
		return AlarmCursor{}, nil
	}
	if err != nil {
		return AlarmCursor{}, fmt.Errorf("查询最新报警游标失败: %w", err)
	}
	return cursor, nil
}

// AlarmsAfter 按稳定游标读取新写入的报警及其行为规则，不查询或拼造历史演示数据。
func (r *Repository) AlarmsAfter(ctx context.Context, cursor AlarmCursor, limit int) ([]alarmRecord, error) {
	query := `SELECT t.uuid,t.createTime,COALESCE(j.deviceUuid,''),COALESCE(t.deviceIp,''),
COALESCE(t.deviceName,''),COALESCE(j.jobName,''),COALESCE(t.jobType,''),COALESCE(t.content,''),
COALESCE(j.areaCoordinate,''),COALESCE(t.boxes,''),COALESCE(t.md5,'')
FROM s_mims_task_data t LEFT JOIN s_mims_behavior_job j ON j.uuid=t.jobId
WHERE (t.createTime>? OR (t.createTime=? AND t.uuid>?))
ORDER BY t.createTime,t.uuid LIMIT ?`
	rows, err := r.db.QueryContext(ctx, query, cursor.CreateTime, cursor.CreateTime, cursor.UUID, limit)
	if err != nil {
		return nil, fmt.Errorf("查询新增报警失败: %w", err)
	}
	defer rows.Close()
	items := make([]alarmRecord, 0)
	for rows.Next() {
		var item alarmRecord
		if err := rows.Scan(&item.Cursor.UUID, &item.Cursor.CreateTime, &item.Event.DeviceUUID,
			&item.Event.DeviceIP, &item.Event.DeviceName, &item.Event.JobName, &item.Event.JobType,
			&item.Event.AlarmMsg, &item.Event.AreaCoordinate, &item.Boxes, &item.Event.MD5); err != nil {
			return nil, fmt.Errorf("读取新增报警失败: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
