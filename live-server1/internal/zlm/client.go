package zlm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"webmims-live-zlm/internal/config"
)

var (
	ErrUnavailable = errors.New("zlmediakit unavailable")
	ErrRejected    = errors.New("zlmediakit request rejected")
	ErrNotReady    = errors.New("zlmediakit media not ready")
)

type Client struct {
	base       string
	secret     string
	vhost      string
	app        string
	retryCount int
	rtpType    int
	ready      time.Duration
	http       *http.Client
}

type Proxy struct {
	Key    string
	VHost  string
	App    string
	Stream string
}

type Media struct {
	Schema           string  `json:"schema"`
	VHost            string  `json:"vhost"`
	App              string  `json:"app"`
	Stream           string  `json:"stream"`
	ReaderCount      int     `json:"readerCount"`
	TotalReaderCount int     `json:"totalReaderCount"`
	BytesSpeed       int64   `json:"bytesSpeed"`
	Tracks           []Track `json:"tracks"`
}

type Track struct {
	CodecType     int    `json:"codec_type"`
	CodecTypeName string `json:"codec_type_name"`
	CodecID       int    `json:"codec_id"`
	CodecIDName   string `json:"codec_id_name"`
}

type apiResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func New(cfg config.ZLMediaKitConfig) (*Client, error) {
	secretBody, err := os.ReadFile(cfg.SecretFile)
	if err != nil {
		return nil, fmt.Errorf("read zlmediakit secret: %w", err)
	}
	secret := strings.TrimSpace(string(secretBody))
	if secret == "" {
		return nil, fmt.Errorf("zlmediakit secret is empty")
	}
	requestTimeout, _ := cfg.RequestDuration()
	readyTimeout, _ := cfg.ReadyDuration()
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// ZLM API 是受信的内部控制面，不应被宿主机 HTTP_PROXY 劫持或转发。
	transport.Proxy = nil
	return &Client{
		base:       strings.TrimRight(cfg.APIBase, "/"),
		secret:     secret,
		vhost:      cfg.VHost,
		app:        cfg.App,
		retryCount: cfg.RetryCount,
		rtpType:    cfg.RTPType,
		ready:      readyTimeout,
		http:       &http.Client{Timeout: requestTimeout, Transport: transport},
	}, nil
}

// AddPull 创建原生 RTSP 拉流代理。source 只发送给 ZLM，不进入返回错误和日志。
func (c *Client) AddPull(ctx context.Context, stream, source string) (Proxy, error) {
	values := c.baseValues(stream)
	values.Set("url", source)
	values.Set("enable_rtsp", "1")
	values.Set("enable_rtmp", "1")
	values.Set("enable_hls", "1")
	values.Set("enable_mp4", "0")
	values.Set("rtp_type", strconv.Itoa(c.rtpType))
	values.Set("retry_count", strconv.Itoa(c.retryCount))
	values.Set("timeout_sec", strconv.Itoa(int(c.http.Timeout.Seconds())))
	response, err := c.call(ctx, "/index/api/addStreamProxy", values)
	if err != nil {
		return Proxy{}, err
	}
	var data struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(response.Data, &data); err != nil || strings.TrimSpace(data.Key) == "" {
		return Proxy{}, ErrRejected
	}
	return Proxy{Key: data.Key, VHost: c.vhost, App: c.app, Stream: stream}, nil
}

func (c *Client) DeletePull(ctx context.Context, key string) error {
	values := url.Values{"key": {key}}
	response, err := c.call(ctx, "/index/api/delStreamProxy", values)
	if err != nil {
		return err
	}
	var data struct {
		Flag bool `json:"flag"`
	}
	if err := json.Unmarshal(response.Data, &data); err != nil {
		return ErrRejected
	}
	return nil
}

func (c *Client) AddPush(ctx context.Context, schema, app, stream, destination string) (string, error) {
	values := url.Values{
		"schema": {schema}, "vhost": {c.vhost}, "app": {app}, "stream": {stream},
		"dst_url": {destination}, "retry_count": {strconv.Itoa(c.retryCount)},
		"rtp_type": {strconv.Itoa(c.rtpType)}, "timeout_sec": {strconv.Itoa(int(c.http.Timeout.Seconds()))},
	}
	response, err := c.call(ctx, "/index/api/addStreamPusherProxy", values)
	if err != nil {
		return "", err
	}
	var data struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(response.Data, &data); err != nil || data.Key == "" {
		return "", ErrRejected
	}
	return data.Key, nil
}

func (c *Client) DeletePush(ctx context.Context, key string) error {
	_, err := c.call(ctx, "/index/api/delStreamPusherProxy", url.Values{"key": {key}})
	return err
}

func (c *Client) WaitReady(ctx context.Context, proxy Proxy) error {
	deadline := time.NewTimer(c.ready)
	defer deadline.Stop()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		media, err := c.List(ctx, "rtsp", proxy.VHost, proxy.App, proxy.Stream)
		if err == nil && len(media) > 0 && hasVideo(media[0].Tracks) {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w: %v", ErrNotReady, ctx.Err())
		case <-deadline.C:
			return ErrNotReady
		case <-ticker.C:
		}
	}
}

// IsReady 只检查指定代理对应的 RTSP publisher，避免把内存中的代理记录误当成真实媒体。
func (c *Client) IsReady(ctx context.Context, proxy Proxy) (bool, error) {
	media, err := c.List(ctx, "rtsp", proxy.VHost, proxy.App, proxy.Stream)
	if err != nil {
		return false, err
	}
	for _, item := range media {
		if item.VHost == proxy.VHost && item.App == proxy.App && item.Stream == proxy.Stream && hasVideo(item.Tracks) {
			return true, nil
		}
	}
	return false, nil
}

func (c *Client) List(ctx context.Context, schema, vhost, app, stream string) ([]Media, error) {
	values := url.Values{}
	for key, value := range map[string]string{"schema": schema, "vhost": vhost, "app": app, "stream": stream} {
		if strings.TrimSpace(value) != "" {
			values.Set(key, value)
		}
	}
	response, err := c.call(ctx, "/index/api/getMediaList", values)
	if err != nil {
		return nil, err
	}
	var media []Media
	if len(response.Data) == 0 || string(response.Data) == "null" {
		return media, nil
	}
	if err := json.Unmarshal(response.Data, &media); err != nil {
		return nil, ErrRejected
	}
	return media, nil
}

func (c *Client) call(ctx context.Context, path string, values url.Values) (apiResponse, error) {
	values.Set("secret", c.secret)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, strings.NewReader(values.Encode()))
	if err != nil {
		return apiResponse{}, ErrUnavailable
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := c.http.Do(request)
	if err != nil {
		return apiResponse{}, ErrUnavailable
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return apiResponse{}, ErrUnavailable
	}
	var result apiResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&result); err != nil {
		return apiResponse{}, ErrRejected
	}
	if result.Code != 0 {
		return apiResponse{}, fmt.Errorf("%w: code=%d", ErrRejected, result.Code)
	}
	return result, nil
}

func (c *Client) baseValues(stream string) url.Values {
	return url.Values{"vhost": {c.vhost}, "app": {c.app}, "stream": {stream}}
}

func hasVideo(tracks []Track) bool {
	for _, track := range tracks {
		if track.CodecType == 0 || strings.EqualFold(track.CodecTypeName, "video") {
			return true
		}
	}
	return false
}
