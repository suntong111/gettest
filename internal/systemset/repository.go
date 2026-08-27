package systemset

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"strings"
)

// Repository 负责系统设置页面相关配置表的数据访问。
type Repository struct{ db *sql.DB }

// NewRepository 创建系统设置数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// GetHeadTail 查询机头机尾单例配置，空表返回零值而不是伪造设备。
func (r *Repository) GetHeadTail(ctx context.Context) (HeadTailConfig, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_head_tail_video`).Scan(&count); err != nil {
		return HeadTailConfig{}, err
	}
	if count > 1 {
		return HeadTailConfig{}, ErrMultipleConfigs
	}
	if count == 0 {
		return HeadTailConfig{}, nil
	}
	var v HeadTailConfig
	err := r.db.QueryRowContext(ctx, `SELECT h.uuid,COALESCE(h.headDeviceUuid,''),COALESCE(h.headSubType,''),COALESCE(head.ip,''),COALESCE(h.tailDeviceUuid,''),COALESCE(h.tailSubType,''),COALESCE(tail.ip,''),COALESCE(h.pollInterval,0)
FROM s_mims_screen_head_tail_video h
LEFT JOIN s_mims_device head ON head.uuid=h.headDeviceUuid
LEFT JOIN s_mims_device tail ON tail.uuid=h.tailDeviceUuid
LIMIT 1`).Scan(&v.UUID, &v.HeadDeviceUUID, &v.HeadSubType, &v.HeadDeviceIP, &v.TailDeviceUUID, &v.TailSubType, &v.TailDeviceIP, &v.PollInterval)
	return v, err
}

// SaveHeadTail 新增或更新唯一的机头机尾配置并返回 UUID。
func (r *Repository) SaveHeadTail(ctx context.Context, v HeadTailConfig) (string, error) {
	current, err := r.GetHeadTail(ctx)
	if err != nil {
		return "", err
	}
	if current.UUID == "" {
		if strings.TrimSpace(v.UUID) == "" {
			v.UUID = newUUID()
		}
		_, err = r.db.ExecContext(ctx, `INSERT INTO s_mims_screen_head_tail_video(uuid,headDeviceUuid,headSubType,tailDeviceUuid,tailSubType,pollInterval) VALUES(?,?,?,?,?,?)`, v.UUID, v.HeadDeviceUUID, v.HeadSubType, v.TailDeviceUUID, v.TailSubType, v.PollInterval)
	} else {
		v.UUID = current.UUID
		_, err = r.db.ExecContext(ctx, `UPDATE s_mims_screen_head_tail_video SET headDeviceUuid=?,headSubType=?,tailDeviceUuid=?,tailSubType=?,pollInterval=? WHERE uuid=?`, v.HeadDeviceUUID, v.HeadSubType, v.TailDeviceUUID, v.TailSubType, v.PollInterval, v.UUID)
	}
	return v.UUID, err
}

// DeviceExists 校验相机 UUID 来自真实设备表。
func (r *Repository) DeviceExists(ctx context.Context, uuid string) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_device WHERE uuid=?`, uuid).Scan(&n)
	return n > 0, err
}

// GetPositionSwitch 查询唯一的相机定位开关配置。
func (r *Repository) GetPositionSwitch(ctx context.Context) (PositionSwitchConfig, error) {
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_position_auto_switch`).Scan(&n); err != nil {
		return PositionSwitchConfig{}, err
	}
	if n == 0 {
		return PositionSwitchConfig{}, ErrNotFound
	}
	if n > 1 {
		return PositionSwitchConfig{}, ErrMultipleConfigs
	}
	var v PositionSwitchConfig
	err := r.db.QueryRowContext(ctx, `SELECT uuid,COALESCE(positionListenPort,0),COALESCE(autoSwitch,0),COALESCE(freePreset,0),COALESCE(workingDirection,0),COALESCE(backSpragEnable,0) FROM s_mims_position_auto_switch LIMIT 1`).Scan(&v.UUID, &v.PositionListenPort, &v.AutoSwitch, &v.FreePreset, &v.WorkingDirection, &v.BackSpragEnable)
	return v, err
}

// SavePositionSwitch 更新唯一的相机定位开关配置。
func (r *Repository) SavePositionSwitch(ctx context.Context, v PositionSwitchConfig) error {
	current, err := r.GetPositionSwitch(ctx)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE s_mims_position_auto_switch SET positionListenPort=?,autoSwitch=?,freePreset=?,workingDirection=?,backSpragEnable=? WHERE uuid=?`, v.PositionListenPort, v.AutoSwitch, v.FreePreset, v.WorkingDirection, v.BackSpragEnable, current.UUID)
	return err
}

// GetCompany 查询唯一的企业信息配置。
func (r *Repository) GetCompany(ctx context.Context) (CompanyInfo, error) {
	var n int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_screen_company_info`).Scan(&n); err != nil {
		return CompanyInfo{}, err
	}
	if n == 0 {
		return CompanyInfo{}, ErrNotFound
	}
	if n > 1 {
		return CompanyInfo{}, ErrMultipleConfigs
	}
	var v CompanyInfo
	err := r.db.QueryRowContext(ctx, `SELECT uuid,COALESCE(name,''),COALESCE(address,''),COALESCE(code,''),COALESCE(person,''),COALESCE(overview,'') FROM s_mims_screen_company_info LIMIT 1`).Scan(&v.UUID, &v.Name, &v.Address, &v.Code, &v.Person, &v.Overview)
	return v, err
}

// SaveCompany 更新唯一企业信息，保留原 UUID。
func (r *Repository) SaveCompany(ctx context.Context, v CompanyInfo) error {
	current, err := r.GetCompany(ctx)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE s_mims_screen_company_info SET name=?,address=?,code=?,person=?,overview=? WHERE uuid=?`, v.Name, v.Address, v.Code, v.Person, v.Overview, current.UUID)
	return err
}

// ListDevicePositions 查询全部设备位置数据。
func (r *Repository) ListDevicePositions(ctx context.Context) ([]DevicePosition, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(position,0),COALESCE(deviceIp,'') FROM s_mims_position_device ORDER BY position,uuid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []DevicePosition{}
	for rows.Next() {
		var v DevicePosition
		if err := rows.Scan(&v.UUID, &v.Position, &v.DeviceIP); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

// ListPositionAnalysis 查询全部位置分析数据。
func (r *Repository) ListPositionAnalysis(ctx context.Context) ([]PositionAnalysis, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(position,0),COALESCE(deviceId,'') FROM s_mims_position_analysis ORDER BY position,uuid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PositionAnalysis{}
	for rows.Next() {
		var v PositionAnalysis
		if err := rows.Scan(&v.UUID, &v.Position, &v.DeviceID); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

// ListStandbyIPs 查询全部备用 IP 数据。
func (r *Repository) ListStandbyIPs(ctx context.Context) ([]StandbyIP, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(ip1,''),COALESCE(ip2,''),COALESCE(onvifPort1,0),COALESCE(onvifPort2,0),COALESCE(sdkPort1,0),COALESCE(sdkPort2,0),COALESCE(rtspPort1,0),COALESCE(rtspPort2,0),COALESCE(rtspUrl1,''),COALESCE(rtspUrl2,''),COALESCE(active,0) FROM s_mims_standby_ip ORDER BY uuid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []StandbyIP{}
	for rows.Next() {
		var v StandbyIP
		if err := rows.Scan(&v.UUID, &v.IP1, &v.IP2, &v.OnvifPort1, &v.OnvifPort2, &v.SDKPort1, &v.SDKPort2, &v.RTSPPort1, &v.RTSPPort2, &v.RTSPURL1, &v.RTSPURL2, &v.Active); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

// ListRelationRows 查询设备关联表所有字段并按 position 排序。
func (r *Repository) ListRelationRows(ctx context.Context) ([]GenericRow, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT * FROM s_mims_position_relation ORDER BY position,uuid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	items := []GenericRow{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		item := GenericRow{}
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				v = string(b)
			}
			item[cols[i]] = v
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ReplaceRows 在事务中用 Excel 解析结果整体替换指定配置表。
func (r *Repository) ReplaceRows(ctx context.Context, table string, columns []string, data [][]any) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "DELETE FROM `"+table+"`"); err != nil {
		return err
	}
	quoted := make([]string, len(columns))
	marks := make([]string, len(columns))
	for i, c := range columns {
		quoted[i] = "`" + c + "`"
		marks[i] = "?"
	}
	stmt := "INSERT INTO `" + table + "` (uuid," + strings.Join(quoted, ",") + ") VALUES (? ," + strings.Join(marks, ",") + ")"
	for _, row := range data {
		args := append([]any{newUUID()}, row...)
		if _, err = tx.ExecContext(ctx, stmt, args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// newUUID 生成 RFC 4122 v4 主键。
func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
