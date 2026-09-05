package task

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"webmims-ai-server/internal/judge"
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
d.uuid,COALESCE(d.deviceId,''),COALESCE(d.deviceName,''),COALESCE(d.ip,''),COALESCE(d.port,0),COALESCE(d.userName,''),COALESCE(d.password,''),
COALESCE(d.manufacturer,''),COALESCE(d.deviceType,''),COALESCE(d.vmsUrl,''),COALESCE(d.channelNum,0),
COALESCE(d.nvrIp,''),COALESCE(d.nvrPassword,''),COALESCE(d.nvrChannel,0)
FROM s_mims_behavior_job j JOIN s_mims_device d ON d.uuid=j.deviceUuid WHERE j.uuid=?`, jobID).Scan(
		&item.JobID, &item.DeviceUUID, &item.JobType, &item.AnalysisType, &item.Enable, &item.JobName, &item.AreaCoordinate, &item.ExecWeek, &item.ExecTime, &item.IllegalThreshold, &item.IllegalConfirm, &item.RepeatTime, &item.Sensitivity, &item.Device.UUID, &item.Device.DeviceID, &item.Device.DeviceName, &item.Device.IP, &item.Device.Port, &item.Device.UserName, &item.Device.Password, &item.Device.Manufacturer, &item.Device.DeviceType, &item.Device.VMSURL, &item.Device.ChannelNum, &item.Device.NVRIP, &item.Device.NVRPassword, &item.Device.NVRChannel)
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

// LoadActiveJobs 读取所有启用的行为任务及其设备信息，用于初始化二判运行时。
// 与 Find 使用相同的联表与字段，仅增加 enable=1 过滤。
func (r *Repository) LoadActiveJobs(ctx context.Context) ([]Detail, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT j.uuid,j.deviceUuid,COALESCE(j.jobType,''),COALESCE(d.analysisType,0),COALESCE(j.enable,0),
COALESCE(j.jobName,''),COALESCE(j.areaCoordinate,''),COALESCE(j.execWeek,''),COALESCE(j.execTime,''),
COALESCE(j.illegalThreshold,0),COALESCE(j.illegalConfirm,0),COALESCE(j.repeatTime,0),COALESCE(j.sensitivity,0),
d.uuid,COALESCE(d.deviceId,''),COALESCE(d.deviceName,''),COALESCE(d.ip,''),COALESCE(d.port,0),COALESCE(d.userName,''),COALESCE(d.password,''),
COALESCE(d.manufacturer,''),COALESCE(d.deviceType,''),COALESCE(d.vmsUrl,''),COALESCE(d.channelNum,0),
COALESCE(d.nvrIp,''),COALESCE(d.nvrPassword,''),COALESCE(d.nvrChannel,0)
FROM s_mims_behavior_job j JOIN s_mims_device d ON d.uuid=j.deviceUuid WHERE j.enable=1`)
	if err != nil {
		return nil, fmt.Errorf("加载活跃AI任务失败: %w", err)
	}
	defer rows.Close()
	var items []Detail
	for rows.Next() {
		var item Detail
		if err := rows.Scan(&item.JobID, &item.DeviceUUID, &item.JobType, &item.AnalysisType, &item.Enable, &item.JobName, &item.AreaCoordinate, &item.ExecWeek, &item.ExecTime, &item.IllegalThreshold, &item.IllegalConfirm, &item.RepeatTime, &item.Sensitivity, &item.Device.UUID, &item.Device.DeviceID, &item.Device.DeviceName, &item.Device.IP, &item.Device.Port, &item.Device.UserName, &item.Device.Password, &item.Device.Manufacturer, &item.Device.DeviceType, &item.Device.VMSURL, &item.Device.ChannelNum, &item.Device.NVRIP, &item.Device.NVRPassword, &item.Device.NVRChannel); err != nil {
			return nil, fmt.Errorf("扫描AI任务失败: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}

// WriteAlarm 将一条告警写入 s_mims_task_data（移植自 mims addTaskData）。
// 仅写入与告警直接相关的字段，其余列保持数据库默认值（NULL）。
func (r *Repository) WriteAlarm(ctx context.Context, rec judge.AlarmRecord) error {
	uuid := rec.UUID
	if uuid == "" {
		uuid = newUUID()
	}
	boxes, err := json.Marshal(rec.Boxes)
	if err != nil {
		return fmt.Errorf("序列化检测框失败: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `INSERT INTO s_mims_task_data
(uuid,jobId,jobType,createTime,status,deviceIp,deviceName,boxes,content,md5)
VALUES (?,?,?,?,?,?,?,?,?,?)`,
		uuid, rec.JobID, rec.JobType, rec.CreateTime.Format("2006-01-02 15:04:05"),
		rec.Status, rec.DeviceIP, rec.DeviceName, string(boxes), rec.Content, rec.MD5)
	if err != nil {
		return fmt.Errorf("写入告警记录失败: %w", err)
	}
	return nil
}

// newUUID 生成 RFC4122 风格的随机 UUID 字符串（避免引入额外依赖）。
func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", len(b))
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
