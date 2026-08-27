package auxiliary

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repository 只读取辅助控制所需的现有设备连接字段。
type Repository struct{ db *sql.DB }

// NewRepository 创建辅助控制设备数据访问对象。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// FindConnection 按设备UUID读取ONVIF连接信息，不修改数据库。
func (r *Repository) FindConnection(ctx context.Context, uuid string) (DeviceConnection, error) {
	var device DeviceConnection
	err := r.db.QueryRowContext(ctx, `SELECT uuid, COALESCE(protocolType,''), COALESCE(manufacturer,''), COALESCE(ip,''),
COALESCE(port,0), COALESCE(userName,''), COALESCE(password,'')
FROM s_mims_device WHERE uuid = ?`, uuid).Scan(
		&device.UUID, &device.ProtocolType, &device.Manufacturer, &device.IP, &device.Port,
		&device.UserName, &device.Password,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return DeviceConnection{}, ErrDeviceNotFound
	}
	if err != nil {
		return DeviceConnection{}, fmt.Errorf("query auxiliary device: %w", err)
	}
	return device, nil
}
