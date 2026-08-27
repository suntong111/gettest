package useradmin

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrDuplicate     = errors.New("duplicate")
	ErrRoleInUse     = errors.New("role in use")
	ErrInvalidRights = errors.New("invalid rights")
)

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ListUsers(ctx context.Context, page, pageSize int) (int64, []User, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_user").Scan(&total); err != nil {
		return 0, nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT u.userId,u.username,u.roleId,r.rolename,u.nickname,u.telphone,
DATE_FORMAT(u.createTime,'%Y-%m-%d %H:%i:%s'),DATE_FORMAT(u.modifyTime,'%Y-%m-%d %H:%i:%s'),DATE_FORMAT(u.lastLoginTime,'%Y-%m-%d %H:%i:%s')
FROM bss_user u LEFT JOIN bss_role r ON r.roleId=u.roleId
ORDER BY u.createTime DESC,u.userId LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	items := make([]User, 0)
	for rows.Next() {
		var item User
		if err := rows.Scan(&item.UserID, &item.Username, &item.RoleID, &item.RoleName, &item.Nickname, &item.Telephone, &item.CreateTime, &item.ModifyTime, &item.LastLoginTime); err != nil {
			return 0, nil, err
		}
		items = append(items, item)
	}
	return total, items, rows.Err()
}

func (r *Repository) CreateUser(ctx context.Context, in UserInput) error {
	if !r.roleExists(ctx, in.RoleID) {
		return ErrNotFound
	}
	hash := md5.Sum([]byte(in.Password))
	_, err := r.db.ExecContext(ctx, `INSERT INTO bss_user(userId,username,password,roleId,nickname,telphone,createTime,modifyTime) VALUES(?,?,?,?,?,?,NOW(),NOW())`, newUUID(), in.Username, hex.EncodeToString(hash[:]), in.RoleID, in.Nickname, in.Telephone)
	if isDuplicate(err) {
		return ErrDuplicate
	}
	return err
}

func (r *Repository) UpdateUser(ctx context.Context, in UserInput) error {
	if !r.roleExists(ctx, in.RoleID) {
		return ErrNotFound
	}
	res, err := r.db.ExecContext(ctx, `UPDATE bss_user SET roleId=?,nickname=?,telphone=?,modifyTime=NOW() WHERE userId=? AND username=?`, in.RoleID, in.Nickname, in.Telephone, in.UserID, in.Username)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteUser(ctx context.Context, id, currentUserID string) error {
	if id == currentUserID {
		return errors.New("cannot delete current user")
	}
	res, err := r.db.ExecContext(ctx, "DELETE FROM bss_user WHERE userId=?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListRoles(ctx context.Context, page, pageSize int) (int64, []Role, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_role").Scan(&total); err != nil {
		return 0, nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT roleId,rolename,mdesc,rightString,DATE_FORMAT(createTime,'%Y-%m-%d %H:%i:%s'),DATE_FORMAT(modifyTime,'%Y-%m-%d %H:%i:%s') FROM bss_role ORDER BY createTime DESC,roleId LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	items := make([]Role, 0)
	for rows.Next() {
		var item Role
		var rights sql.NullString
		if err := rows.Scan(&item.RoleID, &item.RoleName, &item.Desc, &rights, &item.CreateTime, &item.ModifyTime); err != nil {
			return 0, nil, err
		}
		item.RightIDs = splitRights(rights.String)
		items = append(items, item)
	}
	return total, items, rows.Err()
}

func (r *Repository) CreateRole(ctx context.Context, in RoleInput) error {
	if err := r.validateRights(ctx, in.RightIDs); err != nil {
		return err
	}
	var count int
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_role WHERE rolename=?", in.RoleName).Scan(&count)
	if count > 0 {
		return ErrDuplicate
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO bss_role(roleId,rolename,mdesc,rightString,createTime,modifyTime) VALUES(?,?,?,?,NOW(),NOW())`, newUUID(), in.RoleName, in.Desc, strings.Join(in.RightIDs, ","))
	return err
}
func (r *Repository) UpdateRole(ctx context.Context, in RoleInput) error {
	if err := r.validateRights(ctx, in.RightIDs); err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `UPDATE bss_role SET rolename=?,mdesc=?,rightString=?,modifyTime=NOW() WHERE roleId=?`, in.RoleName, in.Desc, strings.Join(in.RightIDs, ","), in.RoleID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *Repository) DeleteRole(ctx context.Context, id string) error {
	var count int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_user WHERE roleId=?", id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return ErrRoleInUse
	}
	res, err := r.db.ExecContext(ctx, "DELETE FROM bss_role WHERE roleId=?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListRights(ctx context.Context, page, pageSize int) (int64, []Right, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_right").Scan(&total); err != nil {
		return 0, nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT rightId,rightname,parentId,url,DATE_FORMAT(createTime,'%Y-%m-%d %H:%i:%s'),DATE_FORMAT(modifyTime,'%Y-%m-%d %H:%i:%s') FROM bss_right ORDER BY CAST(rightId AS UNSIGNED),rightId LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	items := make([]Right, 0)
	for rows.Next() {
		var x Right
		if err := rows.Scan(&x.RightID, &x.RightName, &x.ParentID, &x.URL, &x.CreateTime, &x.ModifyTime); err != nil {
			return 0, nil, err
		}
		items = append(items, x)
	}
	return total, items, rows.Err()
}

func (r *Repository) roleExists(ctx context.Context, id string) bool {
	var n int
	return r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_role WHERE roleId=?", id).Scan(&n) == nil && n > 0
}
func (r *Repository) validateRights(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return ErrInvalidRights
	}
	q := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, v := range ids {
		args[i] = v
	}
	var n int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(DISTINCT rightId) FROM bss_right WHERE rightId IN ("+q+")", args...).Scan(&n); err != nil {
		return err
	}
	if n != len(ids) {
		return ErrInvalidRights
	}
	return nil
}
func splitRights(s string) []string {
	out := make([]string, 0)
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
func isDuplicate(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Duplicate entry")
}
