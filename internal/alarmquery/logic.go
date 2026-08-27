package alarmquery

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"
)

// Logic contains alarmQuery business rules and is independent from Gin and SQL.
type Logic struct {
	repo *Repository
	log  *zap.Logger
}

// NewLogic creates the business layer for the alarmQuery page.
func NewLogic(repo *Repository, log *zap.Logger) *Logic { return &Logic{repo: repo, log: log} }

// ListAlarms validates filters, queries one page and converts boxes JSON into detBox.
func (l *Logic) ListAlarms(ctx context.Context, filter QueryFilter) (int64, []Alarm, error) {
	if err := normalizeFilter(&filter, true); err != nil {
		return 0, nil, err
	}
	total, err := l.repo.CountAlarms(ctx, filter)
	if err != nil {
		return 0, nil, err
	}
	records, err := l.repo.ListAlarms(ctx, filter)
	if err != nil {
		return 0, nil, err
	}
	return total, decodeRecords(records, l.log), nil
}

// HandleAlarm maps the frontend cmd to the database confirm value and persists the decision.
func (l *Logic) HandleAlarm(ctx context.Context, input HandleInput) error {
	input.UUID = strings.TrimSpace(input.UUID)
	if input.UUID == "" || input.AlarmLevel < 1 || input.AlarmLevel > 4 {
		return ErrInvalidParameter
	}
	confirmValues := map[string]string{"confirm": "yes", "recover": "no", "false": "false"}
	confirm, ok := confirmValues[input.Cmd]
	if !ok {
		return ErrInvalidParameter
	}
	return l.repo.UpdateAlarmResult(ctx, input, confirm)
}

// ExportAlarms creates a real XLSX workbook containing all rows matching the filters.
func (l *Logic) ExportAlarms(ctx context.Context, filter QueryFilter) ([]byte, error) {
	if err := normalizeFilter(&filter, false); err != nil {
		return nil, err
	}
	records, err := l.repo.AllAlarms(ctx, filter)
	if err != nil {
		return nil, err
	}
	return buildAlarmWorkbook(decodeRecords(records, l.log))
}

// ChartShows aggregates matching alarms by day, ISO week or month for the Vue stacked chart.
func (l *Logic) ChartShows(ctx context.Context, filter ChartFilter) ([]TaskChart, error) {
	if filter.Period == "" {
		filter.Period = "day"
	}
	if filter.Period != "day" && filter.Period != "week" && filter.Period != "month" {
		return nil, ErrInvalidParameter
	}
	if err := normalizeFilter(&filter.QueryFilter, false); err != nil {
		return nil, err
	}
	records, err := l.repo.AllAlarms(ctx, filter.QueryFilter)
	if err != nil {
		return nil, err
	}
	counts := map[string]map[string]int{}
	for _, record := range records {
		value, err := time.Parse("2006-01-02 15:04:05", record.CreateTime)
		if err != nil {
			continue
		}
		key := value.Format("2006-01-02")
		if filter.Period == "month" {
			key = value.Format("2006-01")
		}
		if filter.Period == "week" {
			year, week := value.ISOWeek()
			key = fmt.Sprintf("%04d-W%02d", year, week)
		}
		if counts[key] == nil {
			counts[key] = map[string]int{}
		}
		counts[key][record.JobType]++
	}
	periods := make([]string, 0, len(counts))
	for period := range counts {
		periods = append(periods, period)
	}
	sort.Strings(periods)
	result := make([]TaskChart, 0, len(periods))
	for _, period := range periods {
		types := make([]string, 0, len(counts[period]))
		for jobType := range counts[period] {
			types = append(types, jobType)
		}
		sort.Strings(types)
		item := TaskChart{Period: period, JobTypeList: make([]JobTypeCount, 0, len(types))}
		for _, jobType := range types {
			item.JobTypeList = append(item.JobTypeList, JobTypeCount{JobType: jobType, Count: counts[period][jobType]})
		}
		result = append(result, item)
	}
	return result, nil
}

// TodayAlarmLevel returns today's total and the four risk-level counters expected by Vue.
func (l *Logic) TodayAlarmLevel(ctx context.Context) (TodayAlarmLevel, error) {
	filter := QueryFilter{StartTime: time.Now().Format("2006-01-02") + " 00:00:00", EndTime: time.Now().Format("2006-01-02") + " 23:59:59"}
	records, err := l.repo.AllAlarms(ctx, filter)
	if err != nil {
		return TodayAlarmLevel{}, err
	}
	result := TodayAlarmLevel{TodayAlarmCount: len(records)}
	for _, record := range records {
		switch record.AlarmLevel {
		case 1:
			result.AlarmLevel1Count++
		case 2:
			result.AlarmLevel2Count++
		case 3:
			result.AlarmLevel3Count++
		case 4:
			result.AlarmLevel4Count++
		}
	}
	return result, nil
}

// BigDataAnalysis returns a deterministic summary from the same filters when no external AI service is configured.
func (l *Logic) BigDataAnalysis(ctx context.Context, filter QueryFilter) (string, error) {
	if err := normalizeFilter(&filter, false); err != nil {
		return "", err
	}
	records, err := l.repo.AllAlarms(ctx, filter)
	if err != nil {
		return "", err
	}
	if len(records) == 0 {
		return "当前查询条件下暂无报警数据，无法形成趋势分析。", nil
	}
	types := map[string]int{}
	devices := map[string]int{}
	handled := 0
	for _, record := range records {
		types[record.JobType]++
		devices[record.DeviceName]++
		if record.Confirm == "yes" {
			handled++
		}
	}
	topType, typeCount := topCount(types)
	topDevice, deviceCount := topCount(devices)
	return fmt.Sprintf("共分析 %d 条报警；已处理 %d 条，处理率 %.1f%%；最高频报警类型为“%s”(%d 条)；报警最多的主机为“%s”(%d 条)。建议优先复核高频类型与高频主机。", len(records), handled, float64(handled)*100/float64(len(records)), topType, typeCount, topDevice, deviceCount), nil
}

// AlgorithmTypes returns the options used by the alarm-type search select.
func (l *Logic) AlgorithmTypes(ctx context.Context) ([]string, error) {
	return l.repo.ListAlgorithmTypes(ctx)
}

// normalizeFilter 设置分页默认值并统一校验时间、处理结果和报警等级。
func normalizeFilter(filter *QueryFilter, paged bool) error {
	if paged {
		if filter.Page == 0 {
			filter.Page = 1
		}
		if filter.PageSize == 0 {
			filter.PageSize = 7
		}
		if filter.Page < 1 || filter.PageSize < 1 || filter.PageSize > 10000 {
			return ErrInvalidParameter
		}
	}
	var err error
	if filter.StartTime, err = normalizeTime(filter.StartTime, false); err != nil {
		return ErrInvalidParameter
	}
	if filter.EndTime, err = normalizeTime(filter.EndTime, true); err != nil {
		return ErrInvalidParameter
	}
	if filter.StartTime != "" && filter.EndTime != "" && filter.StartTime > filter.EndTime {
		return ErrInvalidParameter
	}
	if filter.Confirm != "" && filter.Confirm != "yes" && filter.Confirm != "no" && filter.Confirm != "false" {
		return ErrInvalidParameter
	}
	if filter.AlarmLevel < 0 || filter.AlarmLevel > 4 {
		return ErrInvalidParameter
	}
	return nil
}

// normalizeTime 接受日期、数据库时间和 ISO 时间，并统一转换为 MySQL 时间格式。
func normalizeTime(value string, end bool) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	layouts := []string{"2006-01-02 15:04:05", "2006-01-02", time.RFC3339, time.RFC3339Nano}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			if layout == "2006-01-02" && end {
				return parsed.Format("2006-01-02") + " 23:59:59", nil
			}
			return parsed.Format("2006-01-02 15:04:05"), nil
		}
	}
	return "", ErrInvalidParameter
}

// decodeRecords 将数据库 boxes JSON 解码为前端要求的 detBox 数组。
func decodeRecords(records []alarmRecord, log *zap.Logger) []Alarm {
	items := make([]Alarm, 0, len(records))
	for _, record := range records {
		item := record.Alarm
		item.DetBox = make([]DetectionBox, 0)
		if record.Boxes != "" {
			if err := json.Unmarshal([]byte(record.Boxes), &item.DetBox); err != nil {
				log.Warn("alarm boxes json ignored", zap.String("uuid", record.UUID), zap.Error(err))
			}
		}
		items = append(items, item)
	}
	return items
}

// topCount 返回统计映射中数量最大的名称和数量，数量相同时保持稳定排序。
func topCount(values map[string]int) (string, int) {
	key := "-"
	count := 0
	for value, current := range values {
		if current > count || current == count && value < key {
			key, count = value, current
		}
	}
	return key, count
}
