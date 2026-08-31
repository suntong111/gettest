package ptz

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/use-go/onvif"
	onvifdevice "github.com/use-go/onvif/device"
	"github.com/use-go/onvif/media"
	onvifptz "github.com/use-go/onvif/ptz"
	"github.com/use-go/onvif/xsd"
	onvifxsd "github.com/use-go/onvif/xsd/onvif"
)

const maxONVIFResponseSize = 1 << 20

// continuousMoveRequest 使用指针表达ONVIF可选轴，避免不同固件拒绝空Zoom、空PanTilt或空Timeout。
// 该类型位于ptz包，use-go/onvif会根据包名把请求发到摄像机返回的PTZ服务XAddr。
type continuousMoveRequest struct {
	XMLName      xml.Name                `xml:"tptz:ContinuousMove"`
	ProfileToken onvifxsd.ReferenceToken `xml:"tptz:ProfileToken"`
	Velocity     optionalPTZSpeed        `xml:"tptz:Velocity"`
}

// optionalPTZSpeed 只序列化当前控制的轴，符合ONVIF PTZ可选轴定义。
type optionalPTZSpeed struct {
	PanTilt *onvifxsd.Vector2D `xml:"onvif:PanTilt,omitempty"`
	Zoom    *onvifxsd.Vector1D `xml:"onvif:Zoom,omitempty"`
}

// Controller 抽象云台硬件调用，便于业务层测试及以后增加厂商 SDK 适配器。
type Controller interface {
	ContinuousMove(ctx context.Context, device DeviceConnection, velocity Velocity) error
	Stop(ctx context.Context, device DeviceConnection, cmd string) error
}

// PresetReader 抽象摄像机预置位读取能力，供preset业务模块复用同一ONVIF会话。
type PresetReader interface {
	GetPresets(ctx context.Context, device DeviceConnection) ([]PresetData, error)
}

// PresetController 抽象预置位读取和转到能力，供preset业务模块复用同一ONVIF会话。
type PresetController interface {
	PresetReader
	GotoPreset(ctx context.Context, device DeviceConnection, presetToken string) error
}

// AuxiliaryCommander 抽象ONVIF Device辅助命令能力，供auxiliary业务模块复用。
type AuxiliaryCommander interface {
	SendAuxiliaryCommand(ctx context.Context, device DeviceConnection, command string) error
}

// cachedSession 保存已认证设备及其首个 Media Profile，保证松开按钮时能快速停止。
type cachedSession struct {
	signature    string
	device       *onvif.Device
	profileToken onvifxsd.ReferenceToken
}

// ONVIFClient 使用纯 Go use-go/onvif 在当前 Gin 进程内直接访问摄像机。
type ONVIFClient struct {
	timeout time.Duration
	mu      sync.RWMutex
	cache   map[string]cachedSession
}

// NewONVIFClient 创建带硬超时和设备会话缓存的 ONVIF Client。
func NewONVIFClient(timeout time.Duration) *ONVIFClient {
	return &ONVIFClient{timeout: timeout, cache: make(map[string]cachedSession)}
}

// ContinuousMove 获取设备 ProfileToken 并发送持续移动命令。
func (c *ONVIFClient) ContinuousMove(ctx context.Context, device DeviceConnection, velocity Velocity) error {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.session(ctx, device)
		if err != nil {
			lastErr = err
			continue
		}
		request := buildContinuousMoveRequest(session.profileToken, velocity)
		if err := callAndCheck(ctx, session.device, request); err == nil {
			return nil
		} else {
			lastErr = err
			c.drop(device.UUID, session.signature)
		}
	}
	return fmt.Errorf("%w: continuous move after rediscovery: %w", ErrONVIFRequest, lastErr)
}

// Stop 按前端最后一个命令停止平移/俯仰轴或变焦轴。
func (c *ONVIFClient) Stop(ctx context.Context, device DeviceConnection, cmd string) error {
	panTilt := cmd != "zoomIn" && cmd != "zoomOut"
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.session(ctx, device)
		if err != nil {
			lastErr = err
			continue
		}
		request := onvifptz.Stop{
			ProfileToken: session.profileToken,
			PanTilt:      xsd.Boolean(panTilt),
			Zoom:         xsd.Boolean(!panTilt),
		}
		if err := callAndCheck(ctx, session.device, request); err == nil {
			return nil
		} else {
			lastErr = err
			c.drop(device.UUID, session.signature)
		}
	}
	return fmt.Errorf("%w: stop after rediscovery: %w", ErrONVIFRequest, lastErr)
}

// GetPresets 复用已认证设备和PTZ Profile，实时读取摄像机中的全部预置位。
func (c *ONVIFClient) GetPresets(ctx context.Context, device DeviceConnection) ([]PresetData, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.session(ctx, device)
		if err != nil {
			lastErr = err
			continue
		}
		response, err := session.device.CallMethod(onvifptz.GetPresets{ProfileToken: session.profileToken})
		if err != nil {
			lastErr = err
			c.drop(device.UUID, session.signature)
			continue
		}
		body, readErr := readAndCloseONVIFResponse(ctx, response)
		if readErr != nil {
			lastErr = readErr
			c.drop(device.UUID, session.signature)
			continue
		}
		presets, decodeErr := decodePresets(body)
		if decodeErr == nil {
			return presets, nil
		}
		lastErr = decodeErr
		c.drop(device.UUID, session.signature)
	}
	return nil, fmt.Errorf("%w: get presets after rediscovery: %w", ErrONVIFRequest, lastErr)
}

// GotoPreset 复用已认证设备和PTZ Profile，并转到摄像机中真实存在的PresetToken。
func (c *ONVIFClient) GotoPreset(ctx context.Context, device DeviceConnection, presetToken string) error {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		session, err := c.session(ctx, device)
		if err != nil {
			lastErr = err
			continue
		}
		request := gotoPresetRequest{ProfileToken: session.profileToken, PresetToken: onvifxsd.ReferenceToken(presetToken)}
		if err := callAndCheck(ctx, session.device, request); err == nil {
			return nil
		} else {
			lastErr = err
			c.drop(device.UUID, session.signature)
		}
	}
	return fmt.Errorf("%w: goto preset after rediscovery: %w", ErrONVIFRequest, lastErr)
}

// SendAuxiliaryCommand 优先使用设备明确公布的PTZ辅助命令；未公布时保留原程序的Device调用兼容路径。
func (c *ONVIFClient) SendAuxiliaryCommand(ctx context.Context, connection DeviceConnection, command string) error {
	if err := c.sendPTZAuxiliaryCommand(ctx, connection, command); err == nil {
		return nil
	} else if errors.Is(err, ErrAuxiliaryUnsupported) {
		// 未公布匹配的PTZ命令时继续尝试原程序使用的Device服务，兼容只实现该服务的设备。
	} else if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrONVIFRequest, err)
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("%w: %w", ErrONVIFRequest, err)
		}
		endpoint := net.JoinHostPort(connection.IP, strconv.Itoa(connection.Port))
		device, err := onvif.NewDevice(onvif.DeviceParams{
			Xaddr:      endpoint,
			Username:   connection.UserName,
			Password:   connection.Password,
			HttpClient: &http.Client{Timeout: c.timeout},
		})
		if err != nil {
			lastErr = err
			continue
		}
		request := onvifdevice.SendAuxiliaryCommand{AuxiliaryCommand: onvifxsd.AuxiliaryData(command)}
		if err := callAndCheck(ctx, device, request); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	if errors.Is(lastErr, ErrAuxiliaryUnsupported) {
		return fmt.Errorf("%w: device auxiliary service rejected %q", ErrAuxiliaryUnsupported, command)
	}
	return fmt.Errorf("%w: send auxiliary command after rediscovery: %w", ErrONVIFRequest, lastErr)
}

// sendPTZAuxiliaryCommand 只在PTZ Node明确公布完全匹配的命令时发送，避免猜测厂家命令。
func (c *ONVIFClient) sendPTZAuxiliaryCommand(ctx context.Context, connection DeviceConnection, command string) error {
	session, err := c.session(ctx, connection)
	if err != nil {
		return err
	}
	response, err := session.device.CallMethod(onvifptz.GetNodes{})
	if err != nil {
		return fmt.Errorf("%w: get PTZ nodes: %w", ErrONVIFRequest, err)
	}
	body, err := readAndCloseONVIFResponse(ctx, response)
	if err != nil {
		return fmt.Errorf("%w: get PTZ nodes: %w", ErrONVIFRequest, err)
	}
	commands, err := decodeAuxiliaryCommands(body)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrONVIFRequest, err)
	}
	if !containsAuxiliaryCommand(commands, command) {
		return fmt.Errorf("%w: PTZ node did not advertise %q", ErrAuxiliaryUnsupported, command)
	}
	request := onvifptz.SendAuxiliaryCommand{
		ProfileToken:  session.profileToken,
		AuxiliaryData: onvifxsd.AuxiliaryData(command),
	}
	if err := callAndCheck(ctx, session.device, request); err != nil {
		if errors.Is(err, ErrAuxiliaryUnsupported) {
			return err
		}
		return fmt.Errorf("%w: send PTZ auxiliary command: %w", ErrONVIFRequest, err)
	}
	return nil
}

// decodeAuxiliaryCommands 解析所有PTZ Node中的重复AuxiliaryCommands元素。
func decodeAuxiliaryCommands(body []byte) ([]string, error) {
	var envelope struct {
		Body struct {
			Response struct {
				Nodes []struct {
					Commands []string `xml:"AuxiliaryCommands"`
				} `xml:"PTZNode"`
			} `xml:"GetNodesResponse"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode PTZ auxiliary commands: %w", err)
	}
	result := make([]string, 0)
	for _, node := range envelope.Body.Response.Nodes {
		for _, command := range node.Commands {
			if command = strings.TrimSpace(command); command != "" {
				result = append(result, command)
			}
		}
	}
	return result, nil
}

func containsAuxiliaryCommand(commands []string, expected string) bool {
	for _, command := range commands {
		if command == expected {
			return true
		}
	}
	return false
}

// gotoPresetRequest 省略可选Speed节点，兼容不接受空Speed的海康、大华旧固件。
type gotoPresetRequest struct {
	XMLName      xml.Name                `xml:"tptz:GotoPreset"`
	ProfileToken onvifxsd.ReferenceToken `xml:"tptz:ProfileToken"`
	PresetToken  onvifxsd.ReferenceToken `xml:"tptz:PresetToken"`
}

// decodePresets 使用切片解析重复Preset节点，规避use-go/onvif v0.0.9只能解析单条的类型缺陷。
func decodePresets(body []byte) ([]PresetData, error) {
	var envelope struct {
		Body struct {
			Response struct {
				Presets []struct {
					Token       string `xml:"token,attr"`
					Name        string `xml:"Name"`
					PTZPosition struct {
						PanTilt struct {
							X float64 `xml:"x,attr"`
							Y float64 `xml:"y,attr"`
						} `xml:"PanTilt"`
					} `xml:"PTZPosition"`
				} `xml:"Preset"`
			} `xml:"GetPresetsResponse"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode presets: %w", err)
	}
	result := make([]PresetData, 0, len(envelope.Body.Response.Presets))
	for _, item := range envelope.Body.Response.Presets {
		if strings.TrimSpace(item.Token) == "" {
			continue
		}
		result = append(result, PresetData{
			Token: strings.TrimSpace(item.Token), Name: strings.TrimSpace(item.Name),
			Pan: item.PTZPosition.PanTilt.X, Tilt: item.PTZPosition.PanTilt.Y,
		})
	}
	return result, nil
}

// buildContinuousMoveRequest 按方向只生成PanTilt或Zoom元素，不写无效空Space和Timeout。
func buildContinuousMoveRequest(profileToken onvifxsd.ReferenceToken, velocity Velocity) continuousMoveRequest {
	request := continuousMoveRequest{ProfileToken: profileToken}
	if velocity.Pan != 0 || velocity.Tilt != 0 {
		request.Velocity.PanTilt = &onvifxsd.Vector2D{X: velocity.Pan, Y: velocity.Tilt}
	}
	if velocity.Zoom != 0 {
		request.Velocity.Zoom = &onvifxsd.Vector1D{X: velocity.Zoom}
	}
	return request
}

// session 复用已经发现的 ONVIF 服务端点和 ProfileToken；连接字段变化时自动重建。
func (c *ONVIFClient) session(ctx context.Context, device DeviceConnection) (cachedSession, error) {
	signature := connectionSignature(device)
	c.mu.RLock()
	session, ok := c.cache[device.UUID]
	c.mu.RUnlock()
	if ok && session.signature == signature {
		return session, nil
	}
	if err := ctx.Err(); err != nil {
		return cachedSession{}, fmt.Errorf("%w: %w", ErrONVIFRequest, err)
	}
	httpClient := &http.Client{Timeout: c.timeout}
	endpoint := net.JoinHostPort(device.IP, strconv.Itoa(device.Port))
	onvifDevice, err := onvif.NewDevice(onvif.DeviceParams{
		Xaddr: endpoint, Username: device.UserName, Password: device.Password, HttpClient: httpClient,
	})
	if err != nil {
		return cachedSession{}, fmt.Errorf("%w: connect device: %w", ErrONVIFRequest, err)
	}
	profileToken, err := getProfileToken(ctx, onvifDevice)
	if err != nil {
		return cachedSession{}, err
	}
	session = cachedSession{signature: signature, device: onvifDevice, profileToken: profileToken}
	c.mu.Lock()
	c.cache[device.UUID] = session
	c.mu.Unlock()
	return session, nil
}

// getProfileToken 优先选择真正绑定PTZConfiguration的Profile，兼容多码流和不同厂家Profile排序。
func getProfileToken(ctx context.Context, device *onvif.Device) (onvifxsd.ReferenceToken, error) {
	response, err := device.CallMethod(media.GetProfiles{})
	if err != nil {
		return "", fmt.Errorf("%w: get profiles: %w", ErrONVIFRequest, err)
	}
	defer response.Body.Close()
	body, err := readONVIFResponse(ctx, response)
	if err != nil {
		return "", fmt.Errorf("%w: get profiles: %w", ErrONVIFRequest, err)
	}
	var envelope struct {
		Body struct {
			Response media.GetProfilesResponse `xml:"GetProfilesResponse"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal(body, &envelope); err != nil {
		return "", fmt.Errorf("%w: decode profiles: %w", ErrONVIFRequest, err)
	}
	return selectProfileToken(envelope.Body.Response.Profiles)
}

// selectProfileToken 兼容厂家对Profile排序和PTZConfiguration字段完整度的差异。
func selectProfileToken(profiles []onvifxsd.Profile) (onvifxsd.ReferenceToken, error) {
	var fallback onvifxsd.ReferenceToken
	for _, profile := range profiles {
		if strings.TrimSpace(string(profile.Token)) == "" {
			continue
		}
		if strings.TrimSpace(string(fallback)) == "" {
			fallback = profile.Token
		}
		if strings.TrimSpace(string(profile.PTZConfiguration.Token)) != "" {
			return profile.Token, nil
		}
	}
	// 少数旧固件不在GetProfiles中返回PTZConfiguration，但仍接受ProfileToken，因此保留首个Token回退。
	if strings.TrimSpace(string(fallback)) == "" {
		return "", ErrProfileUnavailable
	}
	return fallback, nil
}

// callAndCheck 发送一个 ONVIF SOAP 方法并检查 HTTP 状态和 SOAP Fault。
func callAndCheck(ctx context.Context, device *onvif.Device, request any) error {
	response, err := device.CallMethod(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	_, err = readONVIFResponse(ctx, response)
	return err
}

// readAndCloseONVIFResponse 保证摄像机响应体在读取后及时关闭。
func readAndCloseONVIFResponse(ctx context.Context, response *http.Response) ([]byte, error) {
	defer response.Body.Close()
	return readONVIFResponse(ctx, response)
}

// readONVIFResponse 有界读取响应，拒绝非 2xx 状态和 SOAP Fault，避免把凭据写入错误信息。
func readONVIFResponse(ctx context.Context, response *http.Response) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxONVIFResponseSize))
	if err != nil {
		return nil, err
	}
	text := string(body)
	if isAuxiliaryUnsupportedSOAP(text) {
		return nil, ErrAuxiliaryUnsupported
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("camera returned HTTP %d", response.StatusCode)
	}
	if strings.Contains(text, "<Fault") || strings.Contains(text, ":Fault") {
		return nil, fmt.Errorf("camera returned SOAP fault")
	}
	return body, nil
}

// isAuxiliaryUnsupportedSOAP 只识别摄像机明确返回的“不支持辅助命令”，不暴露完整SOAP正文。
func isAuxiliaryUnsupportedSOAP(body string) bool {
	return strings.Contains(body, "AuxiliaryDataNotSupported") ||
		strings.Contains(body, "The requested AuxiliaryCommand is not supported")
}

// connectionSignature 对连接信息做摘要，密码不会作为明文缓存键或日志字段出现。
func connectionSignature(device DeviceConnection) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		device.Manufacturer, device.IP, strconv.Itoa(device.Port), device.UserName, device.Password,
	}, "\x00")))
	return hex.EncodeToString(sum[:])
}

// drop 仅在当前缓存仍属于失败会话时删除，下一次请求将重新发现端点和 Profile。
func (c *ONVIFClient) drop(uuid, signature string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if session, ok := c.cache[uuid]; ok && session.signature == signature {
		delete(c.cache, uuid)
	}
}
