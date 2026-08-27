package live

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
)

// SourceResolver 把现场deviceId、通道和码流映射为codec输入地址。
type SourceResolver interface {
	Resolve(ctx context.Context, request LiveRequest) (string, error)
}

// AnalysisResolver 把API中的受控模型名称映射为codec可读取的本地模型配置。
type AnalysisResolver interface {
	ResolveAnalysis(ctx context.Context, name string) (string, error)
}

// DeviceSource 保存一个设备的主辅码流模板；{channel}会替换为请求通道号。
type DeviceSource struct {
	Main string `json:"main"`
	Sub  string `json:"sub"`
}

const defaultHikvisionRTSPPort = 554

// FileResolver 从独立JSON文件读取现场设备源，不把摄像机凭据写入业务数据库或日志。
type FileResolver struct {
	path               string
	allowRequestSource bool
	mu                 sync.RWMutex
	devices            map[string]DeviceSource
	models             map[string]string
}

// NewFileResolver 创建文件Resolver并立即校验配置格式。
func NewFileResolver(path string, allowRequestSource bool) (*FileResolver, error) {
	resolver := &FileResolver{path: path, allowRequestSource: allowRequestSource}
	if err := resolver.Reload(); err != nil {
		return nil, err
	}
	return resolver, nil
}

// Reload 原子重载设备源配置，失败时保留已有数据。
func (r *FileResolver) Reload() error {
	body, err := os.ReadFile(r.path)
	if err != nil {
		return fmt.Errorf("read device source file: %w", err)
	}
	var file struct {
		Devices map[string]DeviceSource `json:"devices"`
		Models  map[string]string       `json:"models"`
	}
	if err := json.Unmarshal(body, &file); err != nil {
		return fmt.Errorf("decode device source file: %w", err)
	}
	if file.Devices == nil {
		file.Devices = make(map[string]DeviceSource)
	}
	if file.Models == nil {
		file.Models = make(map[string]string)
	}
	r.mu.Lock()
	r.devices = file.Devices
	r.models = file.Models
	r.mu.Unlock()
	return nil
}

// ResolveAnalysis 仅接受配置文件中已登记的模型名称，禁止API传入任意本地路径。
func (r *FileResolver) ResolveAnalysis(_ context.Context, name string) (string, error) {
	r.mu.RLock()
	model, ok := r.models[strings.TrimSpace(name)]
	r.mu.RUnlock()
	model = strings.TrimSpace(model)
	if !ok || model == "" {
		return "", ErrAnalysisNotFound
	}
	return model, nil
}

// Resolve 优先使用受控设备映射，仅在明确启用时接受请求自带源地址。
func (r *FileResolver) Resolve(_ context.Context, request LiveRequest) (string, error) {
	if request.IP != "" {
		return buildDeviceRTSP(request)
	}
	if r.allowRequestSource && request.SourceURL != "" {
		return request.SourceURL, nil
	}
	r.mu.RLock()
	device, ok := r.devices[string(request.DeviceID)]
	r.mu.RUnlock()
	if !ok {
		return "", ErrSourceNotFound
	}
	source := device.Main
	if request.SubType == "sub" {
		source = device.Sub
	}
	source = strings.TrimSpace(strings.ReplaceAll(source, "{channel}", strconv.Itoa(request.ChannelID)))
	if source == "" {
		return "", ErrSourceNotFound
	}
	return source, nil
}

// buildDeviceRTSP 按原VMS已验证的海康、大华规则生成设备直连RTSP地址。
func buildDeviceRTSP(request LiveRequest) (string, error) {
	credentials := url.UserPassword(request.UserName, request.Password)
	// 数据库port保存设备管理和ONVIF端口；海康视频拉流固定使用默认RTSP端口554。
	rtspPort := request.Port
	if request.Manufacturer == "hk" {
		rtspPort = defaultHikvisionRTSPPort
	}
	address := net.JoinHostPort(request.IP, strconv.Itoa(rtspPort))
	streamIndex := "01"
	if request.SubType == "sub" {
		streamIndex = "02"
	}
	var path string
	switch request.Manufacturer {
	case "hk":
		path = fmt.Sprintf("/Streaming/Channels/%d%s?transportmode=unicast", request.ChannelID, streamIndex)
	case "dh":
		subtype := 0
		if request.SubType == "sub" {
			subtype = 1
		}
		path = fmt.Sprintf("/cam/realmonitor?channel=%d&subtype=%d", request.ChannelID, subtype)
	default:
		return "", ErrInvalidParameter
	}
	return (&url.URL{Scheme: "rtsp", User: credentials, Host: address, Path: strings.SplitN(path, "?", 2)[0], RawQuery: queryPart(path)}).String(), nil
}

// queryPart 提取受控RTSP模板的查询参数。
func queryPart(path string) string {
	parts := strings.SplitN(path, "?", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return ""
}
