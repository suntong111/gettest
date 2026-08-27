package hardwareextension

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repository 访问已存在的传感器快照表和电池配置表。
type Repository struct{ db *sql.DB }

// NewRepository 创建外部硬件扩展数据访问对象。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// ListDetectors 返回数据库中现有传感器清单，不新增演示设备。
func (r *Repository) ListDetectors(ctx context.Context) ([]DetectorItem, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(name,'') FROM s_mims_detector ORDER BY uuid`)
	if err != nil {
		return nil, fmt.Errorf("查询传感器清单失败: %w", err)
	}
	defer rows.Close()
	items := make([]DetectorItem, 0)
	for rows.Next() {
		var item DetectorItem
		if err := rows.Scan(&item.UUID, &item.Name); err != nil {
			return nil, fmt.Errorf("读取传感器清单失败: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// FindDetector 按 UUID 返回采集程序最后写入的传感器快照。
func (r *Repository) FindDetector(ctx context.Context, uuid string) (Detector, error) {
	var item Detector
	err := r.db.QueryRowContext(ctx, `SELECT uuid,COALESCE(name,''),COALESCE(status,''),COALESCE(value,0)
FROM s_mims_detector WHERE uuid=?`, uuid).Scan(&item.UUID, &item.Name, &item.Status, &item.Value)
	if errors.Is(err, sql.ErrNoRows) {
		return Detector{}, ErrNotFound
	}
	if err != nil {
		return Detector{}, fmt.Errorf("查询传感器快照失败: %w", err)
	}
	return item, nil
}

// FindBatteryByDeviceIP 按摄像机 IP 返回电池配置；没有配置时返回空对象。
func (r *Repository) FindBatteryByDeviceIP(ctx context.Context, deviceIP string) (BatteryConfig, error) {
	var item BatteryConfig
	err := r.db.QueryRowContext(ctx, `SELECT uuid,COALESCE(deviceIp,''),COALESCE(batteryId,''),
COALESCE(batteryIp,''),COALESCE(batteryPort,0),COALESCE(batteryType,''),COALESCE(batteryBps,0),
COALESCE(dischargeCycle,0),COALESCE(DATE_FORMAT(dischargeTime,'%Y-%m-%d %H:%i:%s'),'')
FROM s_mims_battery WHERE deviceIp=? ORDER BY uuid LIMIT 1`, deviceIP).
		Scan(&item.UUID, &item.DeviceIP, &item.BatteryID, &item.BatteryIP, &item.BatteryPort,
			&item.BatteryType, &item.BatteryBPS, &item.DischargeCycle, &item.DischargeTime)
	if errors.Is(err, sql.ErrNoRows) {
		return BatteryConfig{}, nil
	}
	if err != nil {
		return BatteryConfig{}, fmt.Errorf("查询电池配置失败: %w", err)
	}
	return item, nil
}

// SaveBattery 在事务中按 deviceIp 新增或更新唯一的电池配置。
func (r *Repository) SaveBattery(ctx context.Context, item BatteryConfig) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始保存电池配置事务失败: %w", err)
	}
	defer tx.Rollback()
	var existing string
	err = tx.QueryRowContext(ctx, `SELECT uuid FROM s_mims_battery WHERE deviceIp=? ORDER BY uuid LIMIT 1 FOR UPDATE`, item.DeviceIP).Scan(&existing)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.ExecContext(ctx, `INSERT INTO s_mims_battery
(uuid,deviceIp,batteryId,batteryIp,batteryPort,batteryType,batteryBps,dischargeCycle)
VALUES (?,?,?,?,?,?,?,?)`, item.UUID, item.DeviceIP, item.BatteryID, item.BatteryIP,
			item.BatteryPort, item.BatteryType, item.BatteryBPS, item.DischargeCycle)
	case err == nil:
		item.UUID = existing
		_, err = tx.ExecContext(ctx, `UPDATE s_mims_battery SET batteryId=?,batteryIp=?,batteryPort=?,
batteryType=?,batteryBps=?,dischargeCycle=? WHERE uuid=?`, item.BatteryID, item.BatteryIP,
			item.BatteryPort, item.BatteryType, item.BatteryBPS, item.DischargeCycle, existing)
	}
	if err != nil {
		return fmt.Errorf("保存电池配置失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交电池配置事务失败: %w", err)
	}
	return nil
}

// DeleteBattery 按不可猜测 UUID 删除配置，不向控制器发送任何命令。
func (r *Repository) DeleteBattery(ctx context.Context, uuid string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM s_mims_battery WHERE uuid=?`, uuid)
	if err != nil {
		return fmt.Errorf("删除电池配置失败: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// FindBatteryUUIDByDeviceUUID 通过前端摄像机UUID查找关联的电池配置。
func (r *Repository) FindBatteryUUIDByDeviceUUID(ctx context.Context, deviceUUID string) (string, error) {
	var batteryUUID string
	err := r.db.QueryRowContext(ctx, `SELECT b.uuid FROM s_mims_device d
JOIN s_mims_battery b ON b.deviceIp=d.ip WHERE d.uuid=? ORDER BY b.uuid LIMIT 1`, deviceUUID).Scan(&batteryUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("查询设备关联电池失败: %w", err)
	}
	return batteryUUID, nil
}

// InsertBatteryCommandAudit 持久化一次放电请求结果，确保安全拒绝也可审计。
func (r *Repository) InsertBatteryCommandAudit(ctx context.Context, item BatteryCommandAudit) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO s_mims_battery_command
(requestId,batteryUuid,deviceUuid,commandType,state,requestedBy,approvalNo,requestedAt,
 resultCode,resultMessage,payloadHash)
VALUES (?,NULLIF(?,''),NULLIF(?,''),?,?,NULLIF(?,''),NULLIF(?,''),NOW(),?,?,NULLIF(?,''))`,
		item.RequestID, item.BatteryUUID, item.DeviceUUID, item.CommandType, item.State,
		item.RequestedBy, item.ApprovalNo, item.ResultCode, item.ResultMessage, item.PayloadHash)
	if err != nil {
		return fmt.Errorf("保存电池命令审计失败: %w", err)
	}
	return nil
}
