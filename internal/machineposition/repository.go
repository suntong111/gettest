package machineposition

import (
	"context"
	"database/sql"
	"errors"
)

// Repository 只负责定位、位置关系、设备位置和设备表的数据访问。
type Repository struct{ db *sql.DB }

// NewRepository 创建采煤机位置数据访问层。
func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

// LatestMachineState 按接收时间读取定位硬件最后一次写入的位置和方向。
func (r *Repository) LatestMachineState(ctx context.Context) (MachineState, error) {
	var state MachineState
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE(position,0),COALESCE(direction,0),receiveTime
FROM s_mims_position_machine WHERE receiveTime IS NOT NULL ORDER BY receiveTime DESC,uuid LIMIT 1`).Scan(&state.Position, &state.Direction, &state.ReceiveTime)
	if errors.Is(err, sql.ErrNoRows) {
		return MachineState{}, ErrNotFound
	}
	return state, err
}

// RelationAtPosition 读取煤机位置关系，并根据方向选择 left 或 right 字段组。
func (r *Repository) RelationAtPosition(ctx context.Context, position, direction int) (PositionRelation, error) {
	prefix := "left"
	if direction == 2 {
		prefix = "right"
	}
	query := `SELECT COALESCE(` + prefix + `FrontSprag,0),COALESCE(` + prefix + `BackSprag,0),
COALESCE(` + prefix + `Trace1,0),COALESCE(` + prefix + `Trace2,0),COALESCE(` + prefix + `Trace3,0),COALESCE(` + prefix + `Trace4,0),
COALESCE(` + prefix + `Chute1,0),COALESCE(` + prefix + `Chute2,0),COALESCE(` + prefix + `Chute3,0),COALESCE(` + prefix + `Chute4,0)
FROM s_mims_position_relation WHERE position=? ORDER BY uuid LIMIT 1`
	var relation PositionRelation
	err := r.db.QueryRowContext(ctx, query, position).Scan(&relation.Sprag, &relation.BackSprag, &relation.Trace[0], &relation.Trace[1], &relation.Trace[2], &relation.Trace[3], &relation.Chute[0], &relation.Chute[1], &relation.Chute[2], &relation.Chute[3])
	if errors.Is(err, sql.ErrNoRows) {
		return PositionRelation{}, nil
	}
	return relation, err
}

// CameraAtPosition 通过位置编号先查摄像机 IP，再关联真实设备 UUID 和在线状态。
func (r *Repository) CameraAtPosition(ctx context.Context, position int) (CameraRef, error) {
	if position <= 0 {
		return CameraRef{}, nil
	}
	var camera CameraRef
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE(d.uuid,''),COALESCE(p.deviceIp,''),COALESCE(d.status,'')
FROM s_mims_position_device p LEFT JOIN s_mims_device d ON d.ip=p.deviceIp
WHERE p.position=? ORDER BY d.uuid,p.uuid LIMIT 1`, position).Scan(&camera.UUID, &camera.IP, &camera.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return CameraRef{}, nil
	}
	return camera, err
}
