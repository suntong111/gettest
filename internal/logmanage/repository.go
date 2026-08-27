package logmanage

import (
	"context"
	"database/sql"
	"strings"
)

// Repository 只负责 sys_log 和用户名关联的数据访问。
type Repository struct{ db *sql.DB }

// NewRepository 创建日志管理数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// ListLogs 按前端筛选条件分页查询真实日志。
func (r *Repository) ListLogs(ctx context.Context, filter QueryFilter) (int, []Log, error) {
	where, args := buildWhere(filter)
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sys_log`+where, args...).Scan(&total); err != nil {
		return 0, nil, err
	}
	query := `SELECT id,COALESCE(username,''),COALESCE(ip,''),COALESCE(operation,''),COALESCE(method,''),COALESCE(DATE_FORMAT(createTime,'%Y-%m-%d %H:%i:%s'),''),COALESCE(status,''),COALESCE(params,'') FROM sys_log` + where + ` ORDER BY createTime DESC,id DESC LIMIT ? OFFSET ?`
	pageArgs := append(append([]any{}, args...), filter.PageSize, (filter.Page-1)*filter.PageSize)
	rows, err := r.db.QueryContext(ctx, query, pageArgs...)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	items := make([]Log, 0, filter.PageSize)
	for rows.Next() {
		var v Log
		if err := rows.Scan(&v.ID, &v.UserName, &v.IP, &v.Operation, &v.Method, &v.CreatTime, &v.Status, &v.Params); err != nil {
			return 0, nil, err
		}
		items = append(items, v)
	}
	return total, items, rows.Err()
}

// ExportLogs 查询符合筛选条件的全部日志，不受分页影响。
func (r *Repository) ExportLogs(ctx context.Context, filter QueryFilter) ([]Log, error) {
	where, args := buildWhere(filter)
	rows, err := r.db.QueryContext(ctx, `SELECT id,COALESCE(username,''),COALESCE(ip,''),COALESCE(operation,''),COALESCE(method,''),COALESCE(DATE_FORMAT(createTime,'%Y-%m-%d %H:%i:%s'),''),COALESCE(status,''),COALESCE(params,'') FROM sys_log`+where+` ORDER BY createTime DESC,id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Log{}
	for rows.Next() {
		var v Log
		if err := rows.Scan(&v.ID, &v.UserName, &v.IP, &v.Operation, &v.Method, &v.CreatTime, &v.Status, &v.Params); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

// InsertAudit 写入一次已完成的 HTTP 请求审计记录。
func (r *Repository) InsertAudit(ctx context.Context, entry AuditEntry) error {
	username := entry.Username
	if entry.UserID != "" {
		_ = r.db.QueryRowContext(ctx, `SELECT COALESCE(username,'') FROM bss_user WHERE userId=?`, entry.UserID).Scan(&username)
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO sys_log(username,operation,method,params,createTime,ip,status) VALUES(?,?,?,?,NOW(),?,?)`, username, entry.Operation, entry.Method, entry.Params, entry.IP, entry.Status)
	return err
}

// buildWhere 构造用户名模糊匹配和闭区间日期筛选 SQL。
func buildWhere(filter QueryFilter) (string, []any) {
	clauses := []string{}
	args := []any{}
	if filter.Username != "" {
		clauses = append(clauses, "username LIKE ?")
		args = append(args, "%"+filter.Username+"%")
	}
	if filter.StartDate != "" {
		clauses = append(clauses, "createTime>=?")
		args = append(args, filter.StartDate+" 00:00:00")
	}
	if filter.EndDate != "" {
		clauses = append(clauses, "createTime<?")
		args = append(args, filter.EndDate+" 23:59:59.999999")
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}
