package ptz

import (
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/use-go/onvif"
	onvifdevice "github.com/use-go/onvif/device"
	onvifxsd "github.com/use-go/onvif/xsd/onvif"
)

// TestHardwareAuxiliaryProbe 仅在设置真实设备环境变量时执行，用于保留可重复的ONVIF辅助命令联调入口。
func TestHardwareAuxiliaryProbe(t *testing.T) {
	ip := os.Getenv("ONVIF_TEST_IP")
	password := os.Getenv("ONVIF_TEST_PASSWORD")
	if ip == "" || password == "" {
		t.Skip("未配置真实ONVIF测试设备")
	}
	port, err := strconv.Atoi(os.Getenv("ONVIF_TEST_PORT"))
	if err != nil || port == 0 {
		port = 80
	}
	connection := DeviceConnection{
		UUID: "hardware-probe", IP: ip, Port: port,
		UserName: os.Getenv("ONVIF_TEST_USERNAME"), Password: password,
	}
	device, err := onvif.NewDevice(onvif.DeviceParams{
		Xaddr: net.JoinHostPort(connection.IP, strconv.Itoa(connection.Port)), Username: connection.UserName,
		Password: connection.Password, HttpClient: &http.Client{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatalf("hardware discovery failed: %v", err)
	}
	response, err := device.CallMethod(onvifdevice.SendAuxiliaryCommand{AuxiliaryCommand: onvifxsd.AuxiliaryData("tt:Wiper|off")})
	if err != nil {
		t.Fatalf("hardware auxiliary call failed: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		t.Fatalf("hardware auxiliary HTTP %d SOAP=%s", response.StatusCode, body)
	}
}
