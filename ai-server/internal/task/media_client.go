package task

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// MediaResult 是live-server1成功建立开发板RTSP代理后的播放地址。
type MediaResult struct {
	Status  string
	RTMP    string
	HTTPFLV string
	HLS     string
}

// MediaClient 调用当前已确认的live-server1 /control/pull协议。
type MediaClient struct {
	client      *http.Client
	manageBase  string
	httpFlvBase string
	hlsBase     string
}

// NewMediaClient 创建开发板RTSP代理客户端。
func NewMediaClient(timeout time.Duration, manageBase, httpFlvBase, hlsBase string) *MediaClient {
	return &MediaClient{client: &http.Client{Timeout: timeout}, manageBase: strings.TrimRight(manageBase, "/"), httpFlvBase: strings.TrimRight(httpFlvBase, "/"), hlsBase: strings.TrimRight(hlsBase, "/")}
}

// OpenBoard 只创建当前任务的一条ZLM拉流代理。
func (c *MediaClient) OpenBoard(ctx context.Context, streamName, sourceRTSP string) (MediaResult, error) {
	body, _ := json.Marshal(map[string]string{"app": "live", "name": streamName, "url": sourceRTSP})
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.manageBase+"/control/pull", bytes.NewReader(body))
	if err != nil {
		return MediaResult{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(request)
	if err != nil {
		return MediaResult{}, fmt.Errorf("调用媒体拉流接口失败: %w", err)
	}
	defer response.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if response.StatusCode != http.StatusOK {
		return MediaResult{}, fmt.Errorf("%w: live-server1返回%d: %s", ErrMediaUnavailable, response.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	var output struct {
		Status  string `json:"status"`
		RTMPURL string `json:"rtmpUrl"`
	}
	if json.Unmarshal(responseBody, &output) != nil || output.Status == "" || output.RTMPURL == "" {
		return MediaResult{}, ErrMediaUnavailable
	}
	path := "/live/" + streamName
	return MediaResult{Status: output.Status, RTMP: output.RTMPURL, HTTPFLV: c.httpFlvBase + path + ".flv", HLS: c.hlsBase + path + ".m3u8"}, nil
}

// CloseBoard 只删除指定任务的一条拉流代理。
func (c *MediaClient) CloseBoard(ctx context.Context, streamName string) error {
	body, _ := json.Marshal(map[string]string{"app": "live", "name": streamName})
	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.manageBase+"/control/pull", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(request)
	if err != nil {
		return fmt.Errorf("调用媒体停止接口失败: %w", err)
	}
	defer response.Body.Close()
	// live-server1对不存在的会话返回404；停止一条已经不存在的流属于幂等操作，不应报错，
	// 否则启动失败后的清理和重复停止都会失败。
	if response.StatusCode == http.StatusNotFound {
		return nil
	}
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		return fmt.Errorf("%w: live-server1返回%d: %s", ErrMediaUnavailable, response.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}
