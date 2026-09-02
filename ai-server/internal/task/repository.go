package task

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repository 只读取现有设备和行为规则，不新增未经确认的业务表。
type Repository struct{ db *sql.DB }

// NewRepository 创建AI任务数据访问对象。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// Find 按行为规则UUID读取任务参数和内部设备连接字段。
func (r *Repository) Find(ctx context.Context, jobID string) (Detail, error) {
	var item Detail
	err := r.db.QueryRowContext(ctx, `SELECT j.uuid,j.deviceUuid,COALESCE(j.jobType,''),COALESCE(d.analysisType,0),COALESCE(j.enable,0),
COALESCE(j.jobName,''),COALESCE(j.areaCoordinate,''),COALESCE(j.execWeek,''),COALESCE(j.execTime,''),
COALESCE(j.illegalThreshold,0),COALESCE(j.illegalConfirm,0),COALESCE(j.repeatTime,0),COALESCE(j.sensitivity,0),
d.uuid,COALESCE(d.deviceId,''),COALESCE(d.ip,''),COALESCE(d.port,0),COALESCE(d.userName,''),COALESCE(d.password,''),
COALESCE(d.manufacturer,''),COALESCE(d.deviceType,''),COALESCE(d.vmsUrl,''),COALESCE(d.channelNum,0),
COALESCE(d.nvrIp,''),COALESCE(d.nvrPassword,''),COALESCE(d.nvrChannel,0)
FROM s_mims_behavior_job j JOIN s_mims_device d ON d.uuid=j.deviceUuid WHERE j.uuid=?`, jobID).Scan(
		&item.JobID, &item.DeviceUUID, &item.JobType, &item.AnalysisType, &item.Enable, &item.JobName, &item.AreaCoordinate, &item.ExecWeek, &item.ExecTime, &item.IllegalThreshold, &item.IllegalConfirm, &item.RepeatTime, &item.Sensitivity, &item.Device.UUID, &item.Device.DeviceID, &item.Device.IP, &item.Device.Port, &item.Device.UserName, &item.Device.Password, &item.Device.Manufacturer, &item.Device.DeviceType, &item.Device.VMSURL, &item.Device.ChannelNum, &item.Device.NVRIP, &item.Device.NVRPassword, &item.Device.NVRChannel)
	if errors.Is(err, sql.ErrNoRows) {
		return Detail{}, ErrTaskNotFound
	}
	if err != nil {
		return Detail{}, fmt.Errorf("查询AI任务详情失败: %w", err)
	}
	return item, nil
}

// ValidateBinding 防止AI使用错误的deviceUuid向其他摄像机规则回报状态或告警。
func (r *Repository) ValidateBinding(ctx context.Context, jobID, deviceUUID string) error {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_behavior_job WHERE uuid=? AND deviceUuid=?`, jobID, deviceUUID).Scan(&count); err != nil {
		return fmt.Errorf("校验AI任务绑定失败: %w", err)
	}
	if count != 1 {
		return ErrBindingMismatch
	}
	return nil
}
