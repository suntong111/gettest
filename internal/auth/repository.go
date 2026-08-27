package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrUserNotFound = errors.New("user not found")

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindByUsername(ctx context.Context, username string) (User, error) {
	var user User
	err := r.db.QueryRowContext(ctx, `SELECT u.userId, u.username, u.password,
u.roleId, r.rolename, r.rightString
FROM bss_user u
LEFT JOIN bss_role r ON r.roleId = u.roleId
WHERE u.username = ?`, username).Scan(
		&user.UserID, &user.Username, &user.PasswordMD5,
		&user.RoleID, &user.RoleName, &user.RightString,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("query login user: %w", err)
	}
	return user, nil
}

func (r *Repository) UpdateLastLogin(ctx context.Context, userID string) error {
	if _, err := r.db.ExecContext(ctx, "UPDATE bss_user SET lastLoginTime = NOW() WHERE userId = ?", userID); err != nil {
		return fmt.Errorf("update last login: %w", err)
	}
	return nil
}
