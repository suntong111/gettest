package realtime

import (
	"context"
	"encoding/json"
	"time"

	"go.uber.org/zap"
	"webmims-api/internal/machineposition"
)

const (
	pollInterval = time.Second
	queryLimit   = 100
)

// machinePositionSource 复用已有定位 Logic，保证首次 REST 与后续 WS 字段一致。
type machinePositionSource interface {
	Get(context.Context) (machineposition.Response, error)
}

// Logic 管理客户端并轮询两个真实事件源：报警表新增记录和定位状态变化。
type Logic struct {
	repo     *Repository
	position machinePositionSource
	log      *zap.Logger
	clients  map[chan Event]struct{}
	register chan chan Event
	remove   chan chan Event
	events   chan Event
}

// NewLogic 创建普通 JSON WebSocket 业务层。
func NewLogic(repo *Repository, position machinePositionSource, log *zap.Logger) *Logic {
	return &Logic{
		repo: repo, position: position, log: log,
		clients: make(map[chan Event]struct{}), register: make(chan chan Event),
		remove: make(chan chan Event), events: make(chan Event, 100),
	}
}

// Run 启动连接中心和真实数据轮询；传入上下文取消后完整退出。
func (l *Logic) Run(ctx context.Context) {
	go l.poll(ctx)
	for {
		select {
		case <-ctx.Done():
			for client := range l.clients {
				close(client)
			}
			return
		case client := <-l.register:
			l.clients[client] = struct{}{}
		case client := <-l.remove:
			if _, exists := l.clients[client]; exists {
				delete(l.clients, client)
				close(client)
			}
		case event := <-l.events:
			for client := range l.clients {
				select {
				case client <- event:
				default:
					l.log.Warn("websocket客户端消费过慢，本条消息已丢弃")
				}
			}
		}
	}
}

// Subscribe 为一个 WebSocket 客户端创建独立的有界消息队列。
func (l *Logic) Subscribe(ctx context.Context) (<-chan Event, func()) {
	client := make(chan Event, 16)
	select {
	case l.register <- client:
	case <-ctx.Done():
		close(client)
		return client, func() {}
	}
	return client, func() {
		select {
		case l.remove <- client:
		case <-ctx.Done():
		}
	}
}

// poll 初始化游标后定期检查真实报警新增和采煤机状态变化。
func (l *Logic) poll(ctx context.Context) {
	cursor, err := l.repo.LatestAlarmCursor(ctx)
	cursorReady := err == nil
	if err != nil {
		l.log.Error("初始化报警推送游标失败", zap.Error(err))
	}
	lastPosition := l.positionFingerprint(ctx)
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !cursorReady {
				cursor, err = l.repo.LatestAlarmCursor(ctx)
				cursorReady = err == nil
				if err != nil {
					l.log.Error("重新初始化报警推送游标失败", zap.Error(err))
				}
			} else {
				cursor = l.pollAlarms(ctx, cursor)
			}
			lastPosition = l.pollPosition(ctx, lastPosition)
		}
	}
}

// pollAlarms 把算法新写入数据库的每条报警转换为旧前端 border JSON 消息。
func (l *Logic) pollAlarms(ctx context.Context, cursor AlarmCursor) AlarmCursor {
	items, err := l.repo.AlarmsAfter(ctx, cursor, queryLimit)
	if err != nil {
		l.log.Error("轮询报警事件失败", zap.Error(err))
		return cursor
	}
	for _, item := range items {
		item.Event.AlarmTime = item.Cursor.CreateTime.Format("2006-01-02 15:04:05")
		item.Event.Total = 1
		item.Event.Image = ""
		item.Event.Data = make([]DetectionBox, 0)
		if item.Event.AreaCoordinate == "" {
			item.Event.AreaCoordinate = `{"region":[]}`
		}
		if item.Boxes != "" {
			if err := json.Unmarshal([]byte(item.Boxes), &item.Event.Data); err != nil {
				l.log.Warn("报警目标框不是有效JSON，按空框推送", zap.String("alarm_uuid", item.Cursor.UUID), zap.Error(err))
			}
		}
		l.publish(ctx, Event{WST: "border", Data: item.Event})
		cursor = item.Cursor
	}
	return cursor
}

// pollPosition 只在真实定位响应发生变化时推送 machinePosition 消息。
func (l *Logic) pollPosition(ctx context.Context, previous string) string {
	response, err := l.position.Get(ctx)
	if err != nil {
		l.log.Error("轮询采煤机定位事件失败", zap.Error(err))
		return previous
	}
	body, err := json.Marshal(response)
	if err != nil {
		l.log.Error("编码采煤机定位事件失败", zap.Error(err))
		return previous
	}
	current := string(body)
	if previous != "" && current != previous {
		l.publish(ctx, Event{WST: "machinePosition", Data: response})
	}
	return current
}

// positionFingerprint 读取启动时状态作为基线，不把启动动作伪装成硬件变化。
func (l *Logic) positionFingerprint(ctx context.Context) string {
	response, err := l.position.Get(ctx)
	if err != nil {
		return ""
	}
	body, err := json.Marshal(response)
	if err != nil {
		return ""
	}
	return string(body)
}

// publish 在服务未停止时把真实事件交给连接中心。
func (l *Logic) publish(ctx context.Context, event Event) {
	select {
	case l.events <- event:
	case <-ctx.Done():
	}
}
