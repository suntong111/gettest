package realtime

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

// Handler 是 GET /ws 普通 JSON WebSocket 的 Gin 控制器。
type Handler struct {
	logic *Logic
	log   *zap.Logger
}

// NewHandler 创建实时事件 WebSocket 控制器。
func NewHandler(logic *Logic, log *zap.Logger) *Handler { return &Handler{logic: logic, log: log} }

// Connect 升级 GET /ws，并持续发送可被前端 JSON.parse 解析的文本帧。
// @Summary 订阅报警和采煤机定位实时事件
// @Tags 实时事件
// @Produce json
// @Router /ws [get]
func (h *Handler) Connect(c *gin.Context) {
	server := websocket.Server{Handshake: validateOrigin, Handler: h.serve}
	server.ServeHTTP(c.Writer, c.Request)
}

// serve 为单个客户端维护读关闭检测和顺序文本帧写入。
func (h *Handler) serve(conn *websocket.Conn) {
	ctx := conn.Request().Context()
	events, unsubscribe := h.logic.Subscribe(ctx)
	defer unsubscribe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		var ignored any
		for {
			if err := websocket.JSON.Receive(conn, &ignored); err != nil {
				return
			}
		}
	}()
	for {
		select {
		case <-done:
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
				return
			}
			if err := websocket.JSON.Send(conn, event); err != nil && !errors.Is(err, io.EOF) {
				h.log.Debug("发送websocket消息失败", zap.Error(err))
				return
			}
		}
	}
}

// validateOrigin 兼容不能携带 token 的旧前端，同时仅接受同源、回环或私网浏览器来源。
func validateOrigin(config *websocket.Config, request *http.Request) error {
	rawOrigin := strings.TrimSpace(request.Header.Get("Origin"))
	if rawOrigin == "" {
		return nil
	}
	origin, err := url.Parse(rawOrigin)
	if err != nil {
		return err
	}
	originHost := origin.Hostname()
	requestHost := request.Host
	if host, _, err := net.SplitHostPort(requestHost); err == nil {
		requestHost = host
	}
	if strings.EqualFold(originHost, requestHost) {
		return nil
	}
	if strings.EqualFold(originHost, "localhost") {
		return nil
	}
	ip := net.ParseIP(originHost)
	if ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
		return nil
	}
	return errors.New("websocket来源不允许")
}
