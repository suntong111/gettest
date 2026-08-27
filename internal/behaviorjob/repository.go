package behaviorjob

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repository 负责访问现有行为规则表和设备表。
type Repository struct{ db *sql.DB }

// NewRepository 创建行为规则数据访问对象。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// List 按规则 UUID 或设备 UUID 查询真实规则数据。
func (r *Repository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	query := `SELECT uuid,COALESCE(deviceUuid,''),COALESCE(jobName,''),COALESCE(jobType,''),
COALESCE(areaCoordinate,''),COALESCE(execWeek,''),COALESCE(execTime,''),
COALESCE(illegalThreshold,0),COALESCE(illegalConfirm,0),COALESCE(repeatTime,0),
COALESCE(sensitivity,0),COALESCE(enable,0) FROM s_mims_behavior_job`
	args := make([]any, 0, 1)
	if filter.UUID != "" {
		query += " WHERE uuid=?"
		args = append(args, filter.UUID)
	} else if filter.DeviceUUID != "" {
		query += " WHERE deviceUuid=?"
		args = append(args, filter.DeviceUUID)
	}
	query += " ORDER BY uuid"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return ListResult{}, fmt.Errorf("查询行为规则失败: %w", err)
	}
	defer rows.Close()
	items := make([]Job, 0)
	for rows.Next() {
		var item Job
		var execTime string
		if err := rows.Scan(&item.UUID, &item.DeviceUUID, &item.JobName, &item.JobType,
			&item.AreaCoordinate, &item.ExecWeek, &execTime, &item.IllegalThreshold,
			&item.IllegalConfirm, &item.RepeatTime, &item.Sensitivity, &item.Enable); err != nil {
			return ListResult{}, fmt.Errorf("读取行为规则失败: %w", err)
		}
		item.ExecTime = decodeExecTime(execTime)
		item.AreaCoordinate = normalizeAreaForResponse(item.AreaCoordinate)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("遍历行为规则失败: %w", err)
	}
	return ListResult{Total: len(items), JobInfoList: items}, nil
}

// Create 在事务中校验设备和唯一规则后新增记录。
func (r *Repository) Create(ctx context.Context, input Job, execTime string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始新增规则事务失败: %w", err)
	}
	defer tx.Rollback()
	if err := ensureDeviceAndUniqueJob(ctx, tx, input.DeviceUUID, ""); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO s_mims_behavior_job
(uuid,deviceUuid,jobName,jobType,areaCoordinate,execWeek,execTime,illegalThreshold,
 illegalConfirm,repeatTime,sensitivity,enable) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		input.UUID, input.DeviceUUID, input.JobName, input.JobType, input.AreaCoordinate,
		input.ExecWeek, execTime, input.IllegalThreshold, input.IllegalConfirm,
		input.RepeatTime, input.Sensitivity, input.Enable)
	if err != nil {
		return fmt.Errorf("新增行为规则失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交新增规则事务失败: %w", err)
	}
	return nil
}

// Update 在事务中校验记录、设备和一设备一规则约束后更新。
func (r *Repository) Update(ctx context.Context, input Job, execTime string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始修改规则事务失败: %w", err)
	}
	defer tx.Rollback()
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_behavior_job WHERE uuid=?`, input.UUID).Scan(&count); err != nil {
		return fmt.Errorf("检查行为规则失败: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}
	if err := ensureDeviceAndUniqueJob(ctx, tx, input.DeviceUUID, input.UUID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE s_mims_behavior_job SET deviceUuid=?,jobName=?,jobType=?,
areaCoordinate=?,execWeek=?,execTime=?,illegalThreshold=?,illegalConfirm=?,repeatTime=?,
sensitivity=?,enable=? WHERE uuid=?`, input.DeviceUUID, input.JobName, input.JobType,
		input.AreaCoordinate, input.ExecWeek, execTime, input.IllegalThreshold,
		input.IllegalConfirm, input.RepeatTime, input.Sensitivity, input.Enable, input.UUID)
	if err != nil {
		return fmt.Errorf("修改行为规则失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交修改规则事务失败: %w", err)
	}
	return nil
}

// Delete 删除指定规则并根据受影响行数判断记录是否存在。
func (r *Repository) Delete(ctx context.Context, uuid string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM s_mims_behavior_job WHERE uuid=?`, uuid)
	if err != nil {
		return fmt.Errorf("删除行为规则失败: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("读取删除结果失败: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

// FindDevice 按 UUID 查询真实抓图连接参数。
func (r *Repository) FindDevice(ctx context.Context, uuid string) (DeviceConnection, error) {
	var item DeviceConnection
	err := r.db.QueryRowContext(ctx, `SELECT uuid,COALESCE(protocolType,''),COALESCE(ip,''),
COALESCE(port,0),COALESCE(userName,''),COALESCE(password,'') FROM s_mims_device WHERE uuid=?`, uuid).
		Scan(&item.UUID, &item.ProtocolType, &item.IP, &item.Port, &item.UserName, &item.Password)
	if errors.Is(err, sql.ErrNoRows) {
		return DeviceConnection{}, ErrDeviceNotFound
	}
	if err != nil {
		return DeviceConnection{}, fmt.Errorf("查询抓图设备失败: %w", err)
	}
	return item, nil
}

// ensureDeviceAndUniqueJob 在当前事务中校验设备存在且没有另一条规则。
func ensureDeviceAndUniqueJob(ctx context.Context, tx *sql.Tx, deviceUUID, excludeUUID string) error {
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_device WHERE uuid=?`, deviceUUID).Scan(&count); err != nil {
		return fmt.Errorf("检查规则设备失败: %w", err)
	}
	if count == 0 {
		return ErrDeviceNotFound
	}
	query := `SELECT COUNT(*) FROM s_mims_behavior_job WHERE deviceUuid=?`
	args := []any{deviceUUID}
	if excludeUUID != "" {
		query += ` AND uuid<>?`
		args = append(args, excludeUUID)
	}
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return fmt.Errorf("检查设备规则失败: %w", err)
	}
	if count > 0 {
		return ErrDeviceHasJob
	}
	return nil
}
