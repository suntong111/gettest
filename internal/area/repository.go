package area

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound      = errors.New("place not found")
	ErrDuplicate     = errors.New("place name duplicated under parent")
	ErrInvalidParent = errors.New("invalid place parent")
	ErrCycle         = errors.New("place hierarchy cycle")
	ErrHasChildren   = errors.New("place has children")
	ErrInUse         = errors.New("place is referenced")
)

// Repository reads and writes the existing bss_place table without changing its schema.
type Repository struct{ db *sql.DB }

// NewRepository creates the area data-access layer.
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// List returns flat records for the Vue listToTreeSelect conversion.
func (r *Repository) List(ctx context.Context, page, pageSize int) (int64, []Place, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_place").Scan(&total); err != nil {
		return 0, nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT placeId,pid,COALESCE(name,''),COALESCE(mainPage,0),COALESCE(keyPlace,0),areaCoordinate,configFile,
DATE_FORMAT(createTime,'%Y-%m-%d %H:%i:%s')
FROM bss_place ORDER BY COALESCE(createTime,'1970-01-01'),placeId LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	items := make([]Place, 0)
	for rows.Next() {
		var item Place
		if err := rows.Scan(&item.PlaceID, &item.PID, &item.Name, &item.MainPage, &item.KeyPlace, &item.AreaCoordinate, &item.ConfigFile, &item.CreateTime); err != nil {
			return 0, nil, err
		}
		items = append(items, item)
	}
	return total, items, rows.Err()
}

// Create validates the hierarchy and inserts one area. Setting mainPage to one
// atomically clears the flag from every other area because the screen has one main area.
func (r *Repository) Create(ctx context.Context, in PlaceInput) error {
	in = normalize(in)
	if err := r.validateParent(ctx, "", in.PID); err != nil {
		return err
	}
	if exists, err := r.duplicateName(ctx, "", in.PID, in.Name); err != nil {
		return err
	} else if exists {
		return ErrDuplicate
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if flag(in.MainPage) == 1 {
		if _, err := tx.ExecContext(ctx, "UPDATE bss_place SET mainPage=0 WHERE mainPage=1"); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO bss_place(placeId,pid,name,mainPage,keyPlace,areaCoordinate,configFile,createTime)
VALUES(?,?,?,?,?,?,?,NOW())`, newUUID(), nullablePID(in.PID), in.Name, flag(in.MainPage), flag(in.KeyPlace), in.AreaCoordinate, in.ConfigFile)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// Update modifies an existing area after checking parent existence, cycles and sibling names.
func (r *Repository) Update(ctx context.Context, in PlaceInput) error {
	in = normalize(in)
	if !r.exists(ctx, in.PlaceID) {
		return ErrNotFound
	}
	if err := r.validateParent(ctx, in.PlaceID, in.PID); err != nil {
		return err
	}
	if exists, err := r.duplicateName(ctx, in.PlaceID, in.PID, in.Name); err != nil {
		return err
	} else if exists {
		return ErrDuplicate
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if flag(in.MainPage) == 1 {
		if _, err := tx.ExecContext(ctx, "UPDATE bss_place SET mainPage=0 WHERE placeId<>? AND mainPage=1", in.PlaceID); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE bss_place SET pid=?,name=?,mainPage=?,keyPlace=?,areaCoordinate=?,configFile=? WHERE placeId=?`,
		nullablePID(in.PID), in.Name, flag(in.MainPage), flag(in.KeyPlace), in.AreaCoordinate, in.ConfigFile, in.PlaceID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// Delete removes an unused leaf area. Children, devices and task data must be moved first.
func (r *Repository) Delete(ctx context.Context, id string) error {
	if !r.exists(ctx, id) {
		return ErrNotFound
	}
	var children int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_place WHERE pid=?", id).Scan(&children); err != nil {
		return err
	}
	if children > 0 {
		return ErrHasChildren
	}
	var references int
	if err := r.db.QueryRowContext(ctx, `SELECT
(SELECT COUNT(*) FROM s_mims_device WHERE placeId=?) +
(SELECT COUNT(*) FROM s_mims_task_data WHERE placeId=?)`, id, id).Scan(&references); err != nil {
		return err
	}
	if references > 0 {
		return ErrInUse
	}
	res, err := r.db.ExecContext(ctx, "DELETE FROM bss_place WHERE placeId=?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) validateParent(ctx context.Context, placeID string, pid *string) error {
	if pid == nil || *pid == "" {
		return nil
	}
	if *pid == placeID {
		return ErrCycle
	}
	current := *pid
	visited := map[string]struct{}{}
	for current != "" {
		if current == placeID {
			return ErrCycle
		}
		if _, ok := visited[current]; ok {
			return ErrCycle
		}
		visited[current] = struct{}{}
		var parent sql.NullString
		err := r.db.QueryRowContext(ctx, "SELECT pid FROM bss_place WHERE placeId=?", current).Scan(&parent)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalidParent
		}
		if err != nil {
			return err
		}
		if !parent.Valid {
			break
		}
		current = strings.TrimSpace(parent.String)
	}
	return nil
}

func (r *Repository) duplicateName(ctx context.Context, placeID string, pid *string, name string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM bss_place
WHERE name=? AND pid <=> ? AND (?='' OR placeId<>?)`, name, nullablePID(pid), placeID, placeID).Scan(&count)
	return count > 0, err
}

func (r *Repository) exists(ctx context.Context, id string) bool {
	var count int
	return r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bss_place WHERE placeId=?", id).Scan(&count) == nil && count > 0
}

func normalize(in PlaceInput) PlaceInput {
	in.Name = strings.TrimSpace(in.Name)
	if in.PID != nil {
		value := strings.TrimSpace(*in.PID)
		if value == "" {
			in.PID = nil
		} else {
			in.PID = &value
		}
	}
	return in
}

func nullablePID(pid *string) any {
	if pid == nil || *pid == "" {
		return nil
	}
	return *pid
}

func flag(value *int) int {
	if value != nil && *value == 1 {
		return 1
	}
	return 0
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
