package ptz

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	onvifxsd "github.com/use-go/onvif/xsd/onvif"
)

// TestBuildVelocity 验证原程序的速度公式和六种前端命令映射。
func TestBuildVelocity(t *testing.T) {
	tests := []struct {
		cmd      string
		speed    int
		velocity Velocity
		value    float64
	}{
		{cmd: "up", speed: 4, velocity: Velocity{Tilt: 0.5}, value: 0.5},
		{cmd: "down", speed: 4, velocity: Velocity{Tilt: -0.5}, value: 0.5},
		{cmd: "left", speed: 4, velocity: Velocity{Pan: -0.5}, value: 0.5},
		{cmd: "right", speed: 4, velocity: Velocity{Pan: 0.5}, value: 0.5},
		{cmd: "zoomIn", speed: 1, velocity: Velocity{Zoom: 0.2}, value: 0.2},
		{cmd: "zoomOut", speed: 7, velocity: Velocity{Zoom: -0.8}, value: 0.8},
	}
	for _, test := range tests {
		got, value, err := buildVelocity(test.cmd, test.speed)
		if err != nil || got != test.velocity || value != test.value {
			t.Fatalf("cmd=%s got=%+v value=%v err=%v", test.cmd, got, value, err)
		}
	}
	if _, _, err := buildVelocity("focusIn", 4); err == nil {
		t.Fatal("unsupported command should fail")
	}
	if _, _, err := buildVelocity("up", 8); err == nil {
		t.Fatal("speed outside 1..7 should fail")
	}
}

// TestDecodeAuxiliaryCommands 验证多个PTZ Node和重复命令都会被完整解析。
func TestDecodeAuxiliaryCommands(t *testing.T) {
	body := []byte(`<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope" xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl" xmlns:tt="http://www.onvif.org/ver10/schema"><s:Body><tptz:GetNodesResponse><tptz:PTZNode token="1"><tt:AuxiliaryCommands>tt:Wiper|on</tt:AuxiliaryCommands><tt:AuxiliaryCommands>tt:Wiper|off</tt:AuxiliaryCommands></tptz:PTZNode><tptz:PTZNode token="2"><tt:AuxiliaryCommands>tt:IRLamper|off</tt:AuxiliaryCommands></tptz:PTZNode></tptz:GetNodesResponse></s:Body></s:Envelope>`)
	commands, err := decodeAuxiliaryCommands(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 3 || !containsAuxiliaryCommand(commands, "tt:Wiper|off") || !containsAuxiliaryCommand(commands, "tt:IRLamper|off") {
		t.Fatalf("unexpected auxiliary commands: %#v", commands)
	}
}

// TestReadONVIFResponseAuxiliaryUnsupported 验证设备SOAP Fault会保留为明确的不支持错误。
func TestReadONVIFResponseAuxiliaryUnsupported(t *testing.T) {
	response := &http.Response{StatusCode: http.StatusInternalServerError, Body: io.NopCloser(strings.NewReader(`<s:Fault><s:Subcode><s:Value>ter:AuxiliaryDataNotSupported</s:Value></s:Subcode><s:Reason><s:Text>The requested AuxiliaryCommand is not supported.</s:Text></s:Reason></s:Fault>`))}
	_, err := readONVIFResponse(context.Background(), response)
	if !errors.Is(err, ErrAuxiliaryUnsupported) {
		t.Fatalf("expected ErrAuxiliaryUnsupported, got %v", err)
	}
}

// TestDecodePresets 验证海康、大华常见的重复Preset节点能够被完整解析。
func TestDecodePresets(t *testing.T) {
	body := []byte(`<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope" xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl" xmlns:tt="http://www.onvif.org/ver10/schema"><s:Body><tptz:GetPresetsResponse><tptz:Preset token="1"><tt:Name>入口</tt:Name><tt:PTZPosition><tt:PanTilt x="0.25" y="-0.5"/></tt:PTZPosition></tptz:Preset><tptz:Preset token="Preset002"><tt:Name>煤机</tt:Name><tt:PTZPosition><tt:PanTilt x="0.75" y="0.5"/></tt:PTZPosition></tptz:Preset></tptz:GetPresetsResponse></s:Body></s:Envelope>`)
	presets, err := decodePresets(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(presets) != 2 || presets[0].Token != "1" || presets[1].Name != "煤机" || presets[1].Pan != 0.75 {
		t.Fatalf("unexpected presets: %#v", presets)
	}
}

// TestManufacturerCompatibility 验证前端厂家值和历史厂家全称统一映射到现有数据库语义。
func TestManufacturerCompatibility(t *testing.T) {
	tests := map[string]string{"hk": "hk", "Hikvision": "hk", "海康": "hk", "dh": "dh", "Dahua": "dh", "大华": "dh", "zn": "zn", "rtsp": "rtsp", "unknown": "other"}
	for input, want := range tests {
		if got := normalizeManufacturer(input); got != want {
			t.Fatalf("manufacturer=%q got=%q want=%q", input, got, want)
		}
	}
}

// TestSelectProfileToken 验证海康多Profile优先PTZ配置和大华旧响应缺字段时的安全回退。
func TestSelectProfileToken(t *testing.T) {
	hikvisionProfiles := []onvifxsd.Profile{
		{Token: "preview-only"},
		{Token: "ptz-profile", PTZConfiguration: onvifxsd.PTZConfiguration{ConfigurationEntity: onvifxsd.ConfigurationEntity{Token: "ptz-config"}}},
	}
	if token, err := selectProfileToken(hikvisionProfiles); err != nil || string(token) != "ptz-profile" {
		t.Fatalf("hikvision profile selection token=%q err=%v", token, err)
	}
	dahuaLegacyProfiles := []onvifxsd.Profile{{Token: "legacy-profile"}}
	if token, err := selectProfileToken(dahuaLegacyProfiles); err != nil || string(token) != "legacy-profile" {
		t.Fatalf("dahua legacy fallback token=%q err=%v", token, err)
	}
}

// TestContinuousMoveOptionalAxes 验证方向和变焦报文只包含当前轴且不发送空Timeout。
func TestContinuousMoveOptionalAxes(t *testing.T) {
	panRequest, err := xml.Marshal(buildContinuousMoveRequest("profile", Velocity{Pan: 0.5}))
	if err != nil {
		t.Fatal(err)
	}
	panXML := string(panRequest)
	if !strings.Contains(panXML, "PanTilt") || strings.Contains(panXML, "onvif:Zoom") || strings.Contains(panXML, "Timeout") {
		t.Fatalf("unexpected pan SOAP: %s", panXML)
	}
	zoomRequest, err := xml.Marshal(buildContinuousMoveRequest("profile", Velocity{Zoom: -0.5}))
	if err != nil {
		t.Fatal(err)
	}
	zoomXML := string(zoomRequest)
	if !strings.Contains(zoomXML, "onvif:Zoom") || strings.Contains(zoomXML, "PanTilt") || strings.Contains(zoomXML, "Timeout") {
		t.Fatalf("unexpected zoom SOAP: %s", zoomXML)
	}
}

// TestONVIFClientMoveAndStop 使用本地 SOAP 模拟器验证发现服务、Profile、移动和停止报文。
func TestONVIFClientMoveAndStop(t *testing.T) {
	var mu sync.Mutex
	requests := make([]string, 0, 4)
	moveAttempts := 0
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		requests = append(requests, string(body))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/soap+xml")
		switch r.URL.Path {
		case "/onvif/device_service":
			fmt.Fprintf(w, `<Envelope><Body><GetCapabilitiesResponse><Capabilities><Media><XAddr>%s/onvif/media_service</XAddr></Media><PTZ><XAddr>%s/onvif/ptz_service</XAddr></PTZ></Capabilities></GetCapabilitiesResponse></Body></Envelope>`, server.URL, server.URL)
		case "/onvif/media_service":
			fmt.Fprint(w, `<Envelope><Body><GetProfilesResponse><Profiles token="profile-1"><Name>main</Name></Profiles></GetProfilesResponse></Body></Envelope>`)
		case "/onvif/ptz_service":
			if strings.Contains(string(body), "ContinuousMove") {
				moveAttempts++
				if moveAttempts == 1 {
					http.Error(w, "stale profile", http.StatusInternalServerError)
					return
				}
				fmt.Fprint(w, `<Envelope><Body><ContinuousMoveResponse/></Body></Envelope>`)
				return
			}
			fmt.Fprint(w, `<Envelope><Body><StopResponse/></Body></Envelope>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, port, found := strings.Cut(parsed.Host, ":")
	if !found {
		t.Fatal("test server has no port")
	}
	portNumber := 0
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	device := DeviceConnection{UUID: "device-1", ProtocolType: "onvif", IP: host, Port: portNumber, UserName: "admin", Password: "secret"}
	client := NewONVIFClient(2 * time.Second)
	if err := client.ContinuousMove(context.Background(), device, Velocity{Pan: 0.5}); err != nil {
		t.Fatalf("continuous move failed: %v", err)
	}
	if err := client.Stop(context.Background(), device, "right"); err != nil {
		t.Fatalf("stop failed: %v", err)
	}

	mu.Lock()
	joined := strings.Join(requests, "\n")
	count := len(requests)
	mu.Unlock()
	if count != 7 || moveAttempts != 2 {
		t.Fatalf("expected rediscovery after stale move and final stop; requests=%d moveAttempts=%d", count, moveAttempts)
	}
	for _, marker := range []string{"GetCapabilities", "GetProfiles", "ContinuousMove", "profile-1", "Stop"} {
		if !strings.Contains(joined, marker) {
			t.Fatalf("SOAP request missing %s", marker)
		}
	}
}

// TestONVIFClientGotoPreset 使用本地SOAP模拟器验证真实ProfileToken和PresetToken进入GotoPreset报文。
func TestONVIFClientGotoPreset(t *testing.T) {
	requests := make([]string, 0, 3)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, string(body))
		w.Header().Set("Content-Type", "application/soap+xml")
		switch r.URL.Path {
		case "/onvif/device_service":
			fmt.Fprintf(w, `<Envelope><Body><GetCapabilitiesResponse><Capabilities><Media><XAddr>%s/onvif/media_service</XAddr></Media><PTZ><XAddr>%s/onvif/ptz_service</XAddr></PTZ></Capabilities></GetCapabilitiesResponse></Body></Envelope>`, server.URL, server.URL)
		case "/onvif/media_service":
			fmt.Fprint(w, `<Envelope><Body><GetProfilesResponse><Profiles token="profile-ptz"><Name>main</Name></Profiles></GetProfilesResponse></Body></Envelope>`)
		case "/onvif/ptz_service":
			fmt.Fprint(w, `<Envelope><Body><GotoPresetResponse/></Body></Envelope>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, port, found := strings.Cut(parsed.Host, ":")
	if !found {
		t.Fatal("test server has no port")
	}
	portNumber := 0
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	device := DeviceConnection{UUID: "device-preset", IP: host, Port: portNumber, UserName: "admin", Password: "secret"}
	client := NewONVIFClient(2 * time.Second)
	if err := client.GotoPreset(context.Background(), device, "Preset001"); err != nil {
		t.Fatalf("goto preset failed: %v", err)
	}
	joined := strings.Join(requests, "\n")
	for _, marker := range []string{"GetCapabilities", "GetProfiles", "GotoPreset", "profile-ptz", "Preset001"} {
		if !strings.Contains(joined, marker) {
			t.Fatalf("SOAP request missing %s", marker)
		}
	}
	if strings.Contains(joined, "<tptz:Speed") {
		t.Fatal("optional empty Speed must not be sent")
	}
}

// TestONVIFClientSendAuxiliaryCommand 验证辅助命令发往Device服务且不携带PTZ ProfileToken。
func TestONVIFClientSendAuxiliaryCommand(t *testing.T) {
	requests := make([]string, 0, 2)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, string(body))
		w.Header().Set("Content-Type", "application/soap+xml")
		if strings.Contains(string(body), "SendAuxiliaryCommand") {
			fmt.Fprint(w, `<Envelope><Body><SendAuxiliaryCommandResponse><AuxiliaryCommandResponse>tt:Wiper|off</AuxiliaryCommandResponse></SendAuxiliaryCommandResponse></Body></Envelope>`)
			return
		}
		fmt.Fprintf(w, `<Envelope><Body><GetCapabilitiesResponse><Capabilities><Device><XAddr>%s/onvif/device_service</XAddr></Device></Capabilities></GetCapabilitiesResponse></Body></Envelope>`, server.URL)
	}))
	defer server.Close()

	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, port, found := strings.Cut(parsed.Host, ":")
	if !found {
		t.Fatal("test server has no port")
	}
	portNumber := 0
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	connection := DeviceConnection{UUID: "device-auxiliary", IP: host, Port: portNumber, UserName: "admin", Password: "secret"}
	client := NewONVIFClient(2 * time.Second)
	if err := client.SendAuxiliaryCommand(context.Background(), connection, "tt:Wiper|off"); err != nil {
		t.Fatalf("send auxiliary command failed: %v", err)
	}
	joined := strings.Join(requests, "\n")
	for _, marker := range []string{"GetCapabilities", "SendAuxiliaryCommand", "tt:Wiper|off"} {
		if !strings.Contains(joined, marker) {
			t.Fatalf("SOAP request missing %s", marker)
		}
	}
	if strings.Contains(joined, "ProfileToken") {
		t.Fatal("Device.SendAuxiliaryCommand must not include PTZ ProfileToken")
	}
}

// TestONVIFClientSendPTZAuxiliaryCommand 验证设备公布命令时使用PTZ服务和真实ProfileToken。
func TestONVIFClientSendPTZAuxiliaryCommand(t *testing.T) {
	requests := make([]string, 0, 4)
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requestBody := string(body)
		requests = append(requests, requestBody)
		w.Header().Set("Content-Type", "application/soap+xml")
		switch r.URL.Path {
		case "/onvif/device_service":
			fmt.Fprintf(w, `<Envelope><Body><GetCapabilitiesResponse><Capabilities><Media><XAddr>%s/onvif/media_service</XAddr></Media><PTZ><XAddr>%s/onvif/ptz_service</XAddr></PTZ></Capabilities></GetCapabilitiesResponse></Body></Envelope>`, server.URL, server.URL)
		case "/onvif/media_service":
			fmt.Fprint(w, `<Envelope><Body><GetProfilesResponse><Profiles token="profile-aux"><Name>main</Name><PTZConfiguration token="ptz-config"/></Profiles></GetProfilesResponse></Body></Envelope>`)
		case "/onvif/ptz_service":
			if strings.Contains(requestBody, "GetNodes") {
				fmt.Fprint(w, `<Envelope><Body><GetNodesResponse><PTZNode token="node-1"><AuxiliaryCommands>tt:Wiper|off</AuxiliaryCommands></PTZNode></GetNodesResponse></Body></Envelope>`)
				return
			}
			fmt.Fprint(w, `<Envelope><Body><SendAuxiliaryCommandResponse><AuxiliaryResponse>tt:Wiper|off</AuxiliaryResponse></SendAuxiliaryCommandResponse></Body></Envelope>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, port, found := strings.Cut(parsed.Host, ":")
	if !found {
		t.Fatal("test server has no port")
	}
	portNumber := 0
	if _, err := fmt.Sscanf(port, "%d", &portNumber); err != nil {
		t.Fatal(err)
	}
	connection := DeviceConnection{UUID: "device-ptz-auxiliary", IP: host, Port: portNumber, UserName: "admin", Password: "secret"}
	client := NewONVIFClient(2 * time.Second)
	if err := client.SendAuxiliaryCommand(context.Background(), connection, "tt:Wiper|off"); err != nil {
		t.Fatalf("send PTZ auxiliary command failed: %v", err)
	}
	joined := strings.Join(requests, "\n")
	for _, marker := range []string{"GetNodes", "SendAuxiliaryCommand", "profile-aux", "tt:Wiper|off"} {
		if !strings.Contains(joined, marker) {
			t.Fatalf("PTZ auxiliary SOAP request missing %s", marker)
		}
	}
}
