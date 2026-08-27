package machineposition

import (
	"context"
	"time"
)

const positionTimeout = 5 * time.Second

// Logic 负责超时状态计算以及位置关系到设备 UUID 的组装。
type Logic struct {
	repo *Repository
	now  func() time.Time
}

// NewLogic 创建采煤机位置业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo, now: time.Now} }

// Get 返回数据库最新硬件状态；关系缺失时保留空设备字段，不伪造相机。
func (l *Logic) Get(ctx context.Context) (Response, error) {
	state, err := l.repo.LatestMachineState(ctx)
	if err != nil {
		return Response{}, err
	}
	relation, err := l.repo.RelationAtPosition(ctx, state.Position, state.Direction)
	if err != nil {
		return Response{}, err
	}
	positions := []int{relation.Sprag, relation.BackSprag, relation.Trace[0], relation.Trace[1], relation.Trace[2], relation.Trace[3], relation.Chute[0], relation.Chute[1], relation.Chute[2], relation.Chute[3]}
	cameras := make([]CameraRef, len(positions))
	for index, position := range positions {
		camera, err := l.repo.CameraAtPosition(ctx, position)
		if err != nil {
			return Response{}, err
		}
		cameras[index] = camera
	}
	status := "normal"
	if state.ReceiveTime.IsZero() || l.now().Sub(state.ReceiveTime) > positionTimeout {
		status = "outTime"
	}
	return Response{
		MachinePosition: state.Position, Direction: state.Direction, MachineStatus: status,
		SpragPosition: relation.Sprag, SpragDeviceUUID: cameras[0].UUID, SpragDeviceIP: cameras[0].IP, SpragDeviceStatus: cameras[0].Status,
		BackSpragPosition: relation.BackSprag, BackSpragDeviceUUID: cameras[1].UUID, BackSpragDeviceIP: cameras[1].IP, BackSpragDeviceStatus: cameras[1].Status,
		Trace1DeviceUUID: cameras[2].UUID, Trace2DeviceUUID: cameras[3].UUID, Trace3DeviceUUID: cameras[4].UUID, Trace4DeviceUUID: cameras[5].UUID,
		Chute1DeviceUUID: cameras[6].UUID, Chute2DeviceUUID: cameras[7].UUID, Chute3DeviceUUID: cameras[8].UUID, Chute4DeviceUUID: cameras[9].UUID,
	}, nil
}
