package device

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type Repository struct{ db *sql.DB }

// NewRepository 创建设备数据访问对象。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// List 按照前端查询条件分页读取设备，并关联区域名称和行为任务编号。
func (r *Repository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	where, args := buildWhere(filter)
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM s_mims_device d"+where, args...).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count devices: %w", err)
	}

	query := `SELECT d.uuid, d.deviceId, d.channelNum, d.protocolType, d.ip, d.port,
d.userName, d.password, d.deviceName, d.deviceType, d.manufacturer, d.vmsUrl,
d.analysisType, d.status, d.nvrIp, d.nvrPassword, d.nvrChannel, d.alarmLevel,
d.placeId, p.name AS placeName,
DATE_FORMAT(d.createTime, '%Y-%m-%d %H:%i:%s') AS createTime,
DATE_FORMAT(d.modifyTime, '%Y-%m-%d %H:%i:%s') AS modifyTime,
j.uuid AS jobUuId
FROM s_mims_device d
LEFT JOIN bss_place p ON p.placeId = d.placeId
LEFT JOIN (
    SELECT deviceUuid, MIN(uuid) AS uuid
    FROM s_mims_behavior_job
    GROUP BY deviceUuid
) j ON j.deviceUuid = d.uuid` + where + ` ORDER BY d.createTime DESC, d.uuid ASC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return ListResult{}, fmt.Errorf("query devices: %w", err)
	}
	defer rows.Close()

	items := make([]Device, 0)
	for rows.Next() {
		var item Device
		if err := rows.Scan(&item.UUID, &item.DeviceID, &item.ChannelNum, &item.ProtocolType,
			&item.IP, &item.Port, &item.UserName, &item.Password, &item.DeviceName,
			&item.DeviceType, &item.Manufacturer, &item.VMSURL, &item.AnalysisType,
			&item.Status, &item.NVRIP, &item.NVRPassword, &item.NVRChannel,
			&item.AlarmLevel, &item.PlaceID, &item.PlaceName, &item.CreateTime,
			&item.ModifyTime, &item.JobUUID); err != nil {
			return ListResult{}, fmt.Errorf("scan device: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate devices: %w", err)
	}
	return ListResult{Total: total, DeviceInfoList: items}, nil
}

// Exists 判断指定设备是否存在。
func (r *Repository) Exists(ctx context.Context, uuid string) (bool, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_device WHERE uuid = ?`, uuid).Scan(&count); err != nil {
		return false, fmt.Errorf("check device: %w", err)
	}
	return count > 0, nil
}

// ListProbeDevices 读取需要通过 ONVIF 检测的摄像机连接信息。
func (r *Repository) ListProbeDevices(ctx context.Context) ([]ProbeDevice, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(ip,''),COALESCE(port,0),
COALESCE(userName,''),COALESCE(password,'') FROM s_mims_device WHERE protocolType='onvif'`)
	if err != nil {
		return nil, fmt.Errorf("query devices for ONVIF probe: %w", err)
	}
	defer rows.Close()

	devices := make([]ProbeDevice, 0)
	for rows.Next() {
		var item ProbeDevice
		if err := rows.Scan(&item.UUID, &item.IP, &item.Port, &item.UserName, &item.Password); err != nil {
			return nil, fmt.Errorf("scan device for ONVIF probe: %w", err)
		}
		devices = append(devices, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate devices for ONVIF probe: %w", err)
	}
	return devices, nil
}

// UpdateProbeResult 保存 ONVIF 检测得到的序列号和在线状态。
func (r *Repository) UpdateProbeResult(ctx context.Context, uuid, deviceID, status string) error {
	var err error
	if deviceID == "" {
		_, err = r.db.ExecContext(ctx, `UPDATE s_mims_device SET status=? WHERE uuid=?`, status, uuid)
	} else {
		_, err = r.db.ExecContext(ctx, `UPDATE s_mims_device SET deviceId=?,status=? WHERE uuid=?`, deviceID, status, uuid)
	}
	if err != nil {
		return fmt.Errorf("update ONVIF probe result: %w", err)
	}
	return nil
}

// PlaceExists 判断设备表单选择的区域是否存在。
func (r *Repository) PlaceExists(ctx context.Context, placeID string) (bool, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bss_place WHERE placeId = ?`, placeID).Scan(&count); err != nil {
		return false, fmt.Errorf("check device place: %w", err)
	}
	return count > 0, nil
}

// HasBehaviorJob 判断设备是否已经配置行为分析任务。
func (r *Repository) HasBehaviorJob(ctx context.Context, uuid string) (bool, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_behavior_job WHERE deviceUuid = ?`, uuid).Scan(&count); err != nil {
		return false, fmt.Errorf("check device behavior job: %w", err)
	}
	return count > 0, nil
}

// ReferenceCount 统计行为任务和监控画面中对设备的引用，防止删除后产生无效配置。
func (r *Repository) ReferenceCount(ctx context.Context, uuid string) (int, error) {
	query := `SELECT
(SELECT COUNT(*) FROM s_mims_behavior_job WHERE deviceUuid = ?) +
(SELECT COUNT(*) FROM s_mims_screen_video WHERE deviceUuid = ?) +
(SELECT COUNT(*) FROM s_mims_screen_head_tail_video WHERE headDeviceUuid = ? OR tailDeviceUuid = ?) +
(SELECT COUNT(*) FROM s_mims_screen_last_alarm_video WHERE deviceUuid = ?)`
	var count int
	if err := r.db.QueryRowContext(ctx, query, uuid, uuid, uuid, uuid, uuid).Scan(&count); err != nil {
		return 0, fmt.Errorf("count device references: %w", err)
	}
	return count, nil
}

// Create 新增设备；硬件状态初始为 offline，后续由独立状态探测任务更新。
func (r *Repository) Create(ctx context.Context, input SaveInput) error {
	query := `INSERT INTO s_mims_device
(uuid, deviceId, channelNum, protocolType, ip, port, userName, password, deviceName,
 deviceType, manufacturer, vmsUrl, analysisType, status, nvrIp, nvrPassword,
 nvrChannel, alarmLevel, placeId, createTime, modifyTime)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'offline', ?, ?, ?, ?, ?, NOW(), NOW())`
	_, err := r.db.ExecContext(ctx, query, input.UUID, input.DeviceID, input.ChannelNum,
		input.ProtocolType, input.IP, input.Port, input.UserName, input.Password,
		input.DeviceName, input.DeviceType, input.Manufacturer, input.VMSURL,
		input.AnalysisType, input.NVRIP, input.NVRPassword, input.NVRChannel,
		input.AlarmLevel, input.PlaceID)
	if err != nil {
		return fmt.Errorf("create device: %w", err)
	}
	return nil
}

// Update 修改设备连接参数，保留运行时 status 并刷新修改时间。
func (r *Repository) Update(ctx context.Context, input SaveInput) error {
	query := `UPDATE s_mims_device SET
deviceId = ?, channelNum = ?, protocolType = ?, ip = ?, port = ?, userName = ?,
password = ?, deviceName = ?, deviceType = ?, manufacturer = ?, vmsUrl = ?,
analysisType = ?, nvrIp = ?, nvrPassword = ?, nvrChannel = ?, alarmLevel = ?,
placeId = ?, modifyTime = NOW()
WHERE uuid = ?`
	_, err := r.db.ExecContext(ctx, query, input.DeviceID, input.ChannelNum,
		input.ProtocolType, input.IP, input.Port, input.UserName, input.Password,
		input.DeviceName, input.DeviceType, input.Manufacturer, input.VMSURL,
		input.AnalysisType, input.NVRIP, input.NVRPassword, input.NVRChannel,
		input.AlarmLevel, input.PlaceID, input.UUID)
	if err != nil {
		return fmt.Errorf("update device: %w", err)
	}
	return nil
}

// Delete 删除指定设备主表记录。
func (r *Repository) Delete(ctx context.Context, uuid string) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM s_mims_device WHERE uuid = ?`, uuid); err != nil {
		return fmt.Errorf("delete device: %w", err)
	}
	return nil
}

// buildWhere 生成设备分页查询使用的参数化 WHERE 条件。
func buildWhere(filter ListFilter) (string, []any) {
	conditions := make([]string, 0, 4)
	args := make([]any, 0, 5)
	if filter.Keyword != "" {
		conditions = append(conditions, "(d.deviceName LIKE ? OR d.deviceId LIKE ? OR d.ip LIKE ?)")
		keyword := "%" + filter.Keyword + "%"
		args = append(args, keyword, keyword, keyword)
	}
	if filter.PlaceID != "" {
		conditions = append(conditions, "d.placeId = ?")
		args = append(args, filter.PlaceID)
	}
	if filter.Status != "" {
		conditions = append(conditions, "d.status = ?")
		args = append(args, filter.Status)
	}
	if filter.AnalysisType != nil {
		conditions = append(conditions, "d.analysisType = ?")
		args = append(args, *filter.AnalysisType)
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}
