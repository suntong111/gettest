package video

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Repository struct{ db *sql.DB }

// NewRepository 创建视频点播设备数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// FindDevice 从真实设备表读取原webMims调用VMS所需字段，不保存动态播放地址。
func (r *Repository) FindDevice(ctx context.Context, uuid string) (Device, error) {
	var device Device
	err := r.db.QueryRowContext(ctx,
		`SELECT uuid,COALESCE(ip,''),COALESCE(port,0),COALESCE(userName,''),COALESCE(password,''),
COALESCE(deviceType,''),COALESCE(manufacturer,''),COALESCE(vmsUrl,''),COALESCE(channelNum,0),
COALESCE(nvrIp,''),COALESCE(nvrPassword,''),COALESCE(nvrChannel,0)
FROM s_mims_device WHERE uuid=?`, uuid,
	).Scan(&device.UUID, &device.IP, &device.Port, &device.UserName, &device.Password, &device.DeviceType,
		&device.Manufacturer, &device.VMSURL, &device.ChannelNum, &device.NVRIP, &device.NVRPassword, &device.NVRChannel)
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, ErrDeviceNotFound
	}
	if err != nil {
		return Device{}, fmt.Errorf("query playback device: %w", err)
	}
	return device, nil
}
