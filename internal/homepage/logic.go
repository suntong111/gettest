package homepage

import (
	"context"
	"strings"
	"time"
	"unicode"
)

// dataRepository 描述首页业务层需要的只读数据能力。
type dataRepository interface {
	TodayAlarmStats(context.Context, time.Time, time.Time) (TodayAlarmResult, error)
	AlarmCountsByDate(context.Context, time.Time, time.Time) ([]DateCount, error)
	DeviceClasses(context.Context) (DeviceClassResult, error)
	DeviceCount(context.Context, []string) (DeviceCountResult, error)
	PlaceDeviceCount(context.Context) (PlaceDeviceResult, error)
	LastAlarmVideo(context.Context) (AlarmVideo, error)
	MachineStatusRecords(context.Context, PageFilter) (MachineStatusResult, error)
}

// Logic 负责首页查询参数、自然日边界和派生比例计算。
type Logic struct {
	repo dataRepository
	now  func() time.Time
}

// NewLogic 创建使用本机业务时区的首页业务层。
func NewLogic(repo dataRepository) *Logic { return &Logic{repo: repo, now: time.Now} }

// TodayDataByJobType 返回当前自然日真实报警统计。
func (l *Logic) TodayDataByJobType(ctx context.Context) (TodayAlarmResult, error) {
	start := dayStart(l.now())
	return l.repo.TodayAlarmStats(ctx, start, start.AddDate(0, 0, 1))
}

// Last7DaysCount 返回含今天在内连续七个自然日的完整时间轴。
func (l *Logic) Last7DaysCount(ctx context.Context) (LastDaysResult, error) {
	today := dayStart(l.now())
	start := today.AddDate(0, 0, -6)
	rows, err := l.repo.AlarmCountsByDate(ctx, start, today.AddDate(0, 0, 1))
	if err != nil {
		return LastDaysResult{}, err
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Date] = row.Count
	}
	result := LastDaysResult{List: make([]DateCount, 0, 7)}
	for offset := 0; offset < 7; offset++ {
		date := start.AddDate(0, 0, offset).Format("2006-01-02")
		result.List = append(result.List, DateCount{Date: date, Count: counts[date]})
	}
	return result, nil
}

// DeviceClasses 返回数据库中实际存在的设备类型。
func (l *Logic) DeviceClasses(ctx context.Context) (DeviceClassResult, error) {
	return l.repo.DeviceClasses(ctx)
}

// DeviceCount 校验前端 codeList 后统计设备状态。
func (l *Logic) DeviceCount(ctx context.Context, rawCodes string) (DeviceCountResult, error) {
	codes, err := parseCodes(rawCodes)
	if err != nil {
		return DeviceCountResult{}, err
	}
	return l.repo.DeviceCount(ctx, codes)
}

// PlaceDeviceCount 返回真实区域设备聚合和派生占比。
func (l *Logic) PlaceDeviceCount(ctx context.Context) (PlaceDeviceResult, error) {
	result, err := l.repo.PlaceDeviceCount(ctx)
	if err != nil {
		return PlaceDeviceResult{}, err
	}
	if result.TotalDevCount > 0 {
		result.KeyPlaceDevPercent = float64(result.KeyPlaceDevCount) / float64(result.TotalDevCount)
	}
	return result, nil
}

// LastAlarmVideo 返回专用关联表中真实存在的设备，没有记录时返回空对象。
func (l *Logic) LastAlarmVideo(ctx context.Context) (AlarmVideo, error) {
	return l.repo.LastAlarmVideo(ctx)
}

// MachineStatusRecords 校验分页参数并读取真实状态变化记录。
func (l *Logic) MachineStatusRecords(ctx context.Context, page, pageSize int) (MachineStatusResult, error) {
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return MachineStatusResult{}, ErrInvalidParameter
	}
	return l.repo.MachineStatusRecords(ctx, PageFilter{Page: page, PageSize: pageSize})
}

// dayStart 计算当前业务时区自然日零点。
func dayStart(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, value.Location())
}

// parseCodes 清理、去重并限制前端逗号分隔的设备类型。
func parseCodes(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return []string{}, nil
	}
	result := make([]string, 0)
	seen := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" || len(item) > 64 || strings.IndexFunc(item, unicode.IsControl) >= 0 {
			return nil, ErrInvalidParameter
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
		if len(result) > 50 {
			return nil, ErrInvalidParameter
		}
	}
	return result, nil
}
