package alarmquery

import (
	"context"
	"database/sql"
	"fmt"
)

// Repository is the persistence layer for the alarmQuery page only.
type Repository struct{ db *sql.DB }

// NewRepository creates an alarm-query repository with the existing database connection.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// CountAlarms counts records matching the current frontend filters.
func (r *Repository) CountAlarms(ctx context.Context, filter QueryFilter) (int64, error) {
	where, args := buildWhere(filter)
	var total int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM s_mims_task_data"+where, args...).Scan(&total)
	return total, err
}

// ListAlarms returns one database page ordered from newest to oldest.
func (r *Repository) ListAlarms(ctx context.Context, filter QueryFilter) ([]alarmRecord, error) {
	where, args := buildWhere(filter)
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	return r.queryAlarms(ctx, where+" ORDER BY createTime DESC,uuid LIMIT ? OFFSET ?", args)
}

// AllAlarms returns all matching alarms for export and deterministic analysis.
func (r *Repository) AllAlarms(ctx context.Context, filter QueryFilter) ([]alarmRecord, error) {
	where, args := buildWhere(filter)
	return r.queryAlarms(ctx, where+" ORDER BY createTime DESC,uuid", args)
}

// UpdateAlarmResult persists one alarm-processing decision without changing the alarm source data.
func (r *Repository) UpdateAlarmResult(ctx context.Context, input HandleInput, confirm string) error {
	result, err := r.db.ExecContext(ctx, `UPDATE s_mims_task_data
SET confirm=?,confirmUser=?,processUser=?,suggestion=?,alarmLevel=?,confirmTime=NOW()
WHERE uuid=?`, confirm, input.ConfirmUser, input.ProcessUser, input.Suggestion, input.AlarmLevel, input.UUID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ListAlgorithmTypes 按确认顺序查询独立算法类型字典，不用任务或报警记录冒充字典。
func (r *Repository) ListAlgorithmTypes(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT name FROM s_mims_algorithm_type ORDER BY sortOrder,uuid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]string, 0)
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		items = append(items, value)
	}
	return items, rows.Err()
}

// queryAlarms 执行统一的报警字段扫描，保证列表、导出和统计使用同一套字段映射。
func (r *Repository) queryAlarms(ctx context.Context, suffix string, args []any) ([]alarmRecord, error) {
	query := `SELECT uuid,COALESCE(jobId,''),COALESCE(jobType,''),
COALESCE(DATE_FORMAT(createTime,'%Y-%m-%d %H:%i:%s'),''),COALESCE(status,''),COALESCE(confirm,''),
COALESCE(confirmUser,''),COALESCE(processUser,''),COALESCE(suggestion,''),
COALESCE(DATE_FORMAT(confirmTime,'%Y-%m-%d %H:%i:%s'),''),COALESCE(alarmLevel,0),COALESCE(placeId,''),
COALESCE(deviceIp,''),COALESCE(deviceName,''),COALESCE(boxes,''),COALESCE(content,''),COALESCE(md5,'')
FROM s_mims_task_data` + suffix
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]alarmRecord, 0)
	for rows.Next() {
		var item alarmRecord
		if err := rows.Scan(&item.UUID, &item.JobID, &item.JobType, &item.CreateTime, &item.Status, &item.Confirm,
			&item.ConfirmUser, &item.ProcessUser, &item.Suggestion, &item.ConfirmTime, &item.AlarmLevel,
			&item.PlaceID, &item.DeviceIP, &item.DeviceName, &item.Boxes, &item.Content, &item.MD5); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// buildWhere 根据前端筛选字段构造参数化 WHERE，所有值都通过占位符传入。
func buildWhere(filter QueryFilter) (string, []any) {
	clauses := make([]string, 0, 7)
	args := make([]any, 0, 7)
	add := func(condition string, value any) {
		clauses = append(clauses, condition)
		args = append(args, value)
	}
	if filter.StartTime != "" {
		add("createTime>=?", filter.StartTime)
	}
	if filter.EndTime != "" {
		add("createTime<=?", filter.EndTime)
	}
	if filter.JobType != "" {
		add("jobType=?", filter.JobType)
	}
	if filter.DeviceName != "" {
		add("deviceName=?", filter.DeviceName)
	}
	if filter.PlaceID != "" {
		add("placeId=?", filter.PlaceID)
	}
	if filter.Confirm != "" {
		add("confirm=?", filter.Confirm)
	}
	if filter.AlarmLevel != 0 {
		add("alarmLevel=?", filter.AlarmLevel)
	}
	if len(clauses) == 0 {
		return "", args
	}
	where := " WHERE "
	for index, clause := range clauses {
		if index > 0 {
			where += " AND "
		}
		where += fmt.Sprintf("(%s)", clause)
	}
	return where, args
}
