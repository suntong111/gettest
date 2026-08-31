package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"webmims-live-zlm/internal/config"
	"webmims-live-zlm/internal/zlm"
)

var (
	ErrInvalid  = errors.New("invalid media control request")
	ErrConflict = errors.New("media proxy conflict")
	ErrMissing  = errors.New("media proxy not found")
)

type Session struct {
	App          string
	Stream       string
	SourceDigest string
	Proxy        zlm.Proxy
	ready        chan struct{}
	err          error
	refs         int
}

type OpenResult struct {
	Status       string `json:"status"`
	Key          string `json:"key"`
	InputRTSPURL string `json:"inputRtspUrl"`
	RTMPURL      string `json:"rtmpUrl"`
}

type Controller struct {
	cfg      config.Config
	client   *zlm.Client
	mu       sync.Mutex
	sessions map[string]*Session
	pushes   map[string]string
}

func New(cfg config.Config, client *zlm.Client) *Controller {
	return &Controller{cfg: cfg, client: client, sessions: make(map[string]*Session), pushes: make(map[string]string)}
}

func (c *Controller) Open(ctx context.Context, app, stream, source string) (OpenResult, error) {
	if err := validateName(app); err != nil || app != c.cfg.ZLMediaKit.App || validateName(stream) != nil || validateRTSP(source) != nil {
		return OpenResult{}, ErrInvalid
	}
	digest := digestSource(source)
	key := app + "/" + stream
	c.mu.Lock()
	if existing := c.sessions[key]; existing != nil {
		if existing.SourceDigest != digest {
			c.mu.Unlock()
			return OpenResult{}, ErrConflict
		}
		ready := existing.ready
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return OpenResult{}, ctx.Err()
		case <-ready:
		}
		if existing.err != nil {
			return OpenResult{}, existing.err
		}
		alive, err := c.client.IsReady(ctx, existing.Proxy)
		if err != nil {
			return OpenResult{}, err
		}
		if !alive {
			replacement := &Session{App: app, Stream: stream, SourceDigest: digest, ready: make(chan struct{}), refs: existing.refs + 1}
			c.mu.Lock()
			if c.sessions[key] != existing {
				c.mu.Unlock()
				return c.Open(ctx, app, stream, source)
			}
			c.sessions[key] = replacement
			c.mu.Unlock()
			// ZLM 已经没有该 publisher；删除操作只针对这一条代理，失败也不阻止用原流名重建。
			if existing.Proxy.Key != "" {
				_ = c.client.DeletePull(context.Background(), existing.Proxy.Key)
			}
			return c.startSession(ctx, key, replacement, source, "restarted")
		}
		c.mu.Lock()
		if c.sessions[key] == existing {
			existing.refs++
		}
		c.mu.Unlock()
		return c.result(existing, "running"), nil
	}
	session := &Session{App: app, Stream: stream, SourceDigest: digest, ready: make(chan struct{}), refs: 1}
	c.sessions[key] = session
	c.mu.Unlock()
	return c.startSession(ctx, key, session, source, "started")
}

func (c *Controller) startSession(ctx context.Context, key string, session *Session, source, status string) (OpenResult, error) {
	proxy, err := c.client.AddPull(ctx, session.Stream, source)
	if err == nil {
		err = c.client.WaitReady(ctx, proxy)
	}
	if err != nil && proxy.Key != "" {
		_ = c.client.DeletePull(context.Background(), proxy.Key)
	}
	c.mu.Lock()
	session.Proxy, session.err = proxy, err
	if err != nil && c.sessions[key] == session {
		delete(c.sessions, key)
	}
	close(session.ready)
	c.mu.Unlock()
	if err != nil {
		return OpenResult{}, err
	}
	return c.result(session, status), nil
}

func (c *Controller) Close(ctx context.Context, app, stream string) error {
	if validateName(app) != nil || validateName(stream) != nil {
		return ErrInvalid
	}
	key := app + "/" + stream
	c.mu.Lock()
	session := c.sessions[key]
	c.mu.Unlock()
	if session == nil {
		return ErrMissing
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-session.ready:
	}
	if session.err != nil {
		return session.err
	}
	c.mu.Lock()
	if c.sessions[key] == session && session.refs > 1 {
		session.refs--
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()
	if err := c.client.DeletePull(ctx, session.Proxy.Key); err != nil {
		return err
	}
	c.mu.Lock()
	if c.sessions[key] == session {
		delete(c.sessions, key)
	}
	c.mu.Unlock()
	return nil
}

func (c *Controller) List(ctx context.Context) ([]zlm.Media, error) {
	return c.client.List(ctx, "rtsp", c.cfg.ZLMediaKit.VHost, c.cfg.ZLMediaKit.App, "")
}

func (c *Controller) StartPush(ctx context.Context, app, stream, destination string) error {
	parsed, err := url.Parse(destination)
	if err != nil || (parsed.Scheme != "rtsp" && parsed.Scheme != "rtmp") || parsed.Host == "" || validateName(app) != nil || validateName(stream) != nil {
		return ErrInvalid
	}
	key := app + "/" + stream
	c.mu.Lock()
	if c.pushes[key] != "" {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()
	proxyKey, err := c.client.AddPush(ctx, "rtsp", app, stream, destination)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.pushes[key] = proxyKey
	c.mu.Unlock()
	return nil
}

func (c *Controller) StopPush(ctx context.Context, app, stream string) error {
	key := app + "/" + stream
	c.mu.Lock()
	proxyKey := c.pushes[key]
	c.mu.Unlock()
	if proxyKey == "" {
		return ErrMissing
	}
	if err := c.client.DeletePush(ctx, proxyKey); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.pushes, key)
	c.mu.Unlock()
	return nil
}

func (c *Controller) result(session *Session, status string) OpenResult {
	path := "/" + session.App + "/" + session.Stream
	return OpenResult{
		Status: status, Key: session.Proxy.Key,
		InputRTSPURL: strings.TrimRight(c.cfg.ZLMediaKit.RTSPPublicBase, "/") + path,
		RTMPURL:      strings.TrimRight(c.cfg.ZLMediaKit.RTMPPublicBase, "/") + path,
	}
}

func validateName(value string) error {
	if value == "" {
		return ErrInvalid
	}
	for _, character := range value {
		if (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || (character >= '0' && character <= '9') || character == '-' || character == '_' {
			continue
		}
		return ErrInvalid
	}
	return nil
}

func validateRTSP(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "rtsp" || parsed.Host == "" || parsed.User == nil {
		return ErrInvalid
	}
	if parsed.User.Username() == "" {
		return ErrInvalid
	}
	if _, exists := parsed.User.Password(); !exists {
		return ErrInvalid
	}
	return nil
}

func digestSource(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:])
}

func (c *Controller) StopAll(ctx context.Context) error {
	c.mu.Lock()
	sessions := make([]*Session, 0, len(c.sessions))
	for _, session := range c.sessions {
		sessions = append(sessions, session)
	}
	c.sessions = make(map[string]*Session)
	c.mu.Unlock()
	var combined error
	for _, session := range sessions {
		select {
		case <-ctx.Done():
			combined = errors.Join(combined, ctx.Err())
			continue
		case <-session.ready:
		}
		if session.err == nil && session.Proxy.Key != "" {
			if err := c.client.DeletePull(ctx, session.Proxy.Key); err != nil {
				combined = errors.Join(combined, fmt.Errorf("close %s/%s: %w", session.App, session.Stream, err))
			}
		}
	}
	return combined
}
