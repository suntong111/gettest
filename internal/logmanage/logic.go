package logmanage

import (
	"context"
	"strings"
	"time"
)

// Logic 负责日志筛选校验、分页和导出业务。
type Logic struct{ repo *Repository }

// NewLogic 创建日志管理业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo} }

// ListLogs 标准化并校验筛选条件后分页查询。
func (l *Logic) ListLogs(ctx context.Context, filter QueryFilter) (int, []Log, error) {
	filter, err := normalizeFilter(filter, true)
	if err != nil {
		return 0, nil, err
	}
	return l.repo.ListLogs(ctx, filter)
}

// ExportLogs 校验筛选条件后查询全部日志并生成真实 XLSX。
func (l *Logic) ExportLogs(ctx context.Context, filter QueryFilter) ([]byte, int, error) {
	filter, err := normalizeFilter(filter, false)
	if err != nil {
		return nil, 0, err
	}
	items, err := l.repo.ExportLogs(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	data, err := buildWorkbook(items)
	return data, len(items), err
}

// normalizeFilter 处理默认分页并校验日期格式和顺序。
func normalizeFilter(filter QueryFilter, paged bool) (QueryFilter, error) {
	filter.Username = strings.TrimSpace(filter.Username)
	filter.StartDate = strings.TrimSpace(filter.StartDate)
	filter.EndDate = strings.TrimSpace(filter.EndDate)
	if paged {
		if filter.Page == 0 {
			filter.Page = 1
		}
		if filter.PageSize == 0 {
			filter.PageSize = 10
		}
		if filter.Page < 1 || filter.PageSize < 1 || filter.PageSize > 1000 {
			return filter, ErrInvalidParameter
		}
	}
	var start, end time.Time
	var err error
	if filter.StartDate != "" {
		start, err = time.Parse("2006-01-02", filter.StartDate)
		if err != nil {
			return filter, ErrInvalidParameter
		}
	}
	if filter.EndDate != "" {
		end, err = time.Parse("2006-01-02", filter.EndDate)
		if err != nil {
			return filter, ErrInvalidParameter
		}
	}
	if !start.IsZero() && !end.IsZero() && start.After(end) {
		return filter, ErrInvalidParameter
	}
	return filter, nil
}
