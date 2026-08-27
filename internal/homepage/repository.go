package homepage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Repository 只读访问首页已有业务表，不创建或修改现场数据。
type Repository struct{ db *sql.DB }

// NewRepository 创建首页数据访问对象。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// TodayAlarmStats 查询给定自然日内的真实报警，并按 jobType 分组。
func (r *Repository) TodayAlarmStats(ctx context.Context, start, end time.Time) (TodayAlarmResult, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT COALESCE(NULLIF(TRIM(jobType),''),'未分类'),COUNT(*)
FROM s_mims_task_data WHERE createTime>=? AND createTime<?
GROUP BY COALESCE(NULLIF(TRIM(jobType),''),'未分类') ORDER BY 1`, start, end)
	if err != nil {
		return TodayAlarmResult{}, fmt.Errorf("查询今日报警统计失败: %w", err)
	}
	defer rows.Close()
	result := TodayAlarmResult{List: make([]AlarmTypeCount, 0)}
	for rows.Next() {
		var item AlarmTypeCount
		if err := rows.Scan(&item.JobType, &item.Count); err != nil {
			return TodayAlarmResult{}, fmt.Errorf("读取今日报警统计失败: %w", err)
		}
		result.Total += item.Count
		result.List = append(result.List, item)
	}
	if err := rows.Err(); err != nil {
		return TodayAlarmResult{}, fmt.Errorf("遍历今日报警统计失败: %w", err)
	}
	return result, nil
}

// AlarmCountsByDate 查询时间范围内每天的真实报警数量。
func (r *Repository) AlarmCountsByDate(ctx context.Context, start, end time.Time) ([]DateCount, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT DATE_FORMAT(createTime,'%Y-%m-%d'),COUNT(*)
FROM s_mims_task_data WHERE createTime>=? AND createTime<?
GROUP BY DATE_FORMAT(createTime,'%Y-%m-%d') ORDER BY 1`, start, end)
	if err != nil {
		return nil, fmt.Errorf("查询七日报警统计失败: %w", err)
	}
	defer rows.Close()
	items := make([]DateCount, 0)
	for rows.Next() {
		var item DateCount
		if err := rows.Scan(&item.Date, &item.Count); err != nil {
			return nil, fmt.Errorf("读取七日报警统计失败: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历七日报警统计失败: %w", err)
	}
	return items, nil
}

// DeviceClasses 从已有设备的非空 deviceType 去重生成类型选项。
func (r *Repository) DeviceClasses(ctx context.Context) (DeviceClassResult, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT DISTINCT TRIM(deviceType) FROM s_mims_device
WHERE deviceType IS NOT NULL AND TRIM(deviceType)<>'' ORDER BY TRIM(deviceType)`)
	if err != nil {
		return DeviceClassResult{}, fmt.Errorf("查询设备类型失败: %w", err)
	}
	defer rows.Close()
	result := DeviceClassResult{List: make([]DeviceClass, 0)}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return DeviceClassResult{}, fmt.Errorf("读取设备类型失败: %w", err)
		}
		result.List = append(result.List, DeviceClass{Name: code, Code: code})
	}
	if err := rows.Err(); err != nil {
		return DeviceClassResult{}, fmt.Errorf("遍历设备类型失败: %w", err)
	}
	return result, nil
}

// DeviceCount 按可选 deviceType 列表统计真实总数和数据库在线状态。
func (r *Repository) DeviceCount(ctx context.Context, codes []string) (DeviceCountResult, error) {
	where := ""
	args := make([]any, 0, len(codes))
	if len(codes) > 0 {
		where = " WHERE deviceType IN (" + strings.TrimRight(strings.Repeat("?,", len(codes)), ",") + ")"
		for _, code := range codes {
			args = append(args, code)
		}
	}
	var result DeviceCountResult
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*),
COALESCE(SUM(CASE WHEN LOWER(TRIM(COALESCE(status,'')))='online' THEN 1 ELSE 0 END),0)
FROM s_mims_device`+where, args...).Scan(&result.TotalCount, &result.OnlineCount)
	if err != nil {
		return DeviceCountResult{}, fmt.Errorf("查询设备在线统计失败: %w", err)
	}
	result.OfflineCount = result.TotalCount - result.OnlineCount
	return result, nil
}

// PlaceDeviceCount 统计全部设备、重点区域设备及每个真实区域的关联设备数。
func (r *Repository) PlaceDeviceCount(ctx context.Context) (PlaceDeviceResult, error) {
	var result PlaceDeviceResult
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(d.uuid),
COALESCE(SUM(CASE WHEN COALESCE(p.keyPlace,0)=1 THEN 1 ELSE 0 END),0)
FROM s_mims_device d LEFT JOIN bss_place p ON p.placeId=d.placeId`).
		Scan(&result.TotalDevCount, &result.KeyPlaceDevCount)
	if err != nil {
		return PlaceDeviceResult{}, fmt.Errorf("查询区域设备总数失败: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT COALESCE(p.name,''),COUNT(d.uuid)
FROM bss_place p LEFT JOIN s_mims_device d ON d.placeId=p.placeId
GROUP BY p.placeId,p.name ORDER BY COALESCE(p.createTime,'1970-01-01'),p.placeId`)
	if err != nil {
		return PlaceDeviceResult{}, fmt.Errorf("查询各区域设备数失败: %w", err)
	}
	defer rows.Close()
	result.PlaceDevList = make([]PlaceDeviceCount, 0)
	for rows.Next() {
		var item PlaceDeviceCount
		if err := rows.Scan(&item.PlaceName, &item.DevCount); err != nil {
			return PlaceDeviceResult{}, fmt.Errorf("读取区域设备数失败: %w", err)
		}
		result.PlaceDevList = append(result.PlaceDevList, item)
	}
	if err := rows.Err(); err != nil {
		return PlaceDeviceResult{}, fmt.Errorf("遍历区域设备数失败: %w", err)
	}
	var unassigned int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_device d
LEFT JOIN bss_place p ON p.placeId=d.placeId WHERE p.placeId IS NULL`).Scan(&unassigned); err != nil {
		return PlaceDeviceResult{}, fmt.Errorf("查询未分配区域设备数失败: %w", err)
	}
	if unassigned > 0 {
		result.PlaceDevList = append(result.PlaceDevList, PlaceDeviceCount{PlaceName: "未分配", DevCount: unassigned})
	}
	return result, nil
}

// LastAlarmVideo 从专用关联表读取当前最后报警视频设备。
func (r *Repository) LastAlarmVideo(ctx context.Context) (AlarmVideo, error) {
	var result AlarmVideo
	err := r.db.QueryRowContext(ctx, `SELECT d.uuid,COALESCE(d.deviceName,''),COALESCE(d.ip,'')
FROM s_mims_screen_last_alarm_video l JOIN s_mims_device d ON d.uuid=l.deviceUuid
ORDER BY l.uuid LIMIT 1`).Scan(&result.DeviceUUID, &result.DeviceName, &result.DeviceIP)
	if errors.Is(err, sql.ErrNoRows) {
		return AlarmVideo{}, nil
	}
	if err != nil {
		return AlarmVideo{}, fmt.Errorf("查询最后报警视频失败: %w", err)
	}
	return result, nil
}

// MachineStatusRecords 分页查询真实采煤机启停变化记录。
func (r *Repository) MachineStatusRecords(ctx context.Context, filter PageFilter) (MachineStatusResult, error) {
	var result MachineStatusResult
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM s_mims_position_machine_record`).Scan(&result.Total); err != nil {
		return MachineStatusResult{}, fmt.Errorf("查询机器状态记录总数失败: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT uuid,COALESCE(status,''),
COALESCE(DATE_FORMAT(createTime,'%Y-%m-%d %H:%i:%s'),'')
FROM s_mims_position_machine_record ORDER BY createTime DESC,uuid DESC LIMIT ? OFFSET ?`,
		filter.PageSize, (filter.Page-1)*filter.PageSize)
	if err != nil {
		return MachineStatusResult{}, fmt.Errorf("查询机器状态记录失败: %w", err)
	}
	defer rows.Close()
	result.List = make([]MachineStatusRecord, 0)
	for rows.Next() {
		var item MachineStatusRecord
		if err := rows.Scan(&item.UUID, &item.Status, &item.CreateTime); err != nil {
			return MachineStatusResult{}, fmt.Errorf("读取机器状态记录失败: %w", err)
		}
		result.List = append(result.List, item)
	}
	if err := rows.Err(); err != nil {
		return MachineStatusResult{}, fmt.Errorf("遍历机器状态记录失败: %w", err)
	}
	return result, nil
}
