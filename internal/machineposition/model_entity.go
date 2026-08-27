package machineposition

import "time"

// MachineState 是定位硬件写入 s_mims_position_machine 的最新状态。
type MachineState struct {
	Position    int
	Direction   int
	ReceiveTime time.Time
}

// PositionRelation 是当前煤机位置按运行方向选择后的相机位置编号。
type PositionRelation struct {
	Sprag     int
	BackSprag int
	Trace     [4]int
	Chute     [4]int
}

// CameraRef 是设备位置编号关联得到的真实摄像机信息。
type CameraRef struct {
	UUID   string
	IP     string
	Status string
}
