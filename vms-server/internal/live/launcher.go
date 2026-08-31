package live

import "context"

// StartSpec 描述一个ZLMediaKit原生拉流会话的输入和可选AI模型。
type StartSpec struct {
	SessionKey string
	Identity   string
	StreamName string
	SourceURL  string
	AIModel    string
}

// Process 抽象已启动的媒体会话。
type Process interface {
	Stop() error
	Done() <-chan error
}

// HealthProcess 可选地报告外部媒体服务中的真实流状态；旧启动器无需实现。
type HealthProcess interface {
	Alive(context.Context) (bool, error)
}

// Launcher 抽象媒体会话启动器，业务测试无需连接真实设备。
type Launcher interface {
	Start(spec StartSpec) (Process, error)
}
