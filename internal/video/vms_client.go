package video

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"webmims-api/config"
)

// VMSClient 封装独立VMS的POST /vms/video，不让Handler直接处理第三方协议。
type VMSClient struct {
	cfg    config.VideoVMSConfig
	client *http.Client
}

// NewVMSClient 创建带固定超时的独立VMS客户端。
func NewVMSClient(cfg config.VideoVMSConfig) *VMSClient {
	return &VMSClient{cfg: cfg, client: &http.Client{Timeout: cfg.RequestTimeout}}
}

// Open 调用真实VMS点播接口，只有VMS确认publisher后才返回播放地址。
func (v *VMSClient) Open(ctx context.Context, endpoint string, payload VMSVideoRequest) (VMSVideoResponse, error) {
	requestURL, err := v.videoURL(endpoint)
	if err != nil {
		return VMSVideoResponse{}, err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return VMSVideoResponse{}, fmt.Errorf("%w: encode request", ErrVMSRequest)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(body))
	if err != nil {
		return VMSVideoResponse{}, fmt.Errorf("%w: create request", ErrVMSRequest)
	}
	request.Header.Set("Content-Type", "application/json")
	if v.cfg.SubjectSaaS != "" {
		request.Header.Set("X-Subject-Saas", v.cfg.SubjectSaaS)
	}
	response, err := v.client.Do(request)
	if err != nil {
		return VMSVideoResponse{}, fmt.Errorf("%w: %v", ErrVMSRequest, err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return VMSVideoResponse{}, fmt.Errorf("%w: read response", ErrVMSRequest)
	}
	if response.StatusCode != http.StatusOK {
		return VMSVideoResponse{}, fmt.Errorf("%w: http_status=%d", ErrVMSRequest, response.StatusCode)
	}
	var result VMSVideoResponse
	if err := json.Unmarshal(responseBody, &result); err != nil || strings.TrimSpace(result.URL) == "" || strings.TrimSpace(result.HTTPFLV) == "" || strings.TrimSpace(result.HLS) == "" {
		return VMSVideoResponse{}, ErrVMSResponse
	}
	return result, nil
}

// videoURL 校验VMS地址并拼接原程序真实路由。
func (v *VMSClient) videoURL(endpoint string) (string, error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return "", ErrVMSNotConfigured
	}
	if !strings.Contains(endpoint, "://") {
		endpoint = "http://" + endpoint
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", ErrVMSNotConfigured
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/vms/video"
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String(), nil
}
