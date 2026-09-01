package device

import (
	"context"
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/use-go/onvif"
	onvifdevice "github.com/use-go/onvif/device"
	"go.uber.org/zap"
)

const onlineCheckInterval = 30 * time.Second

// RunOnlineCheck 在启动时立即检测一次，此后定时刷新设备在线状态和 deviceId。
func RunOnlineCheck(ctx context.Context, repo *Repository, timeout time.Duration, log *zap.Logger) {
	check := func() {
		devices, err := repo.ListProbeDevices(ctx)
		if err != nil {
			log.Error("list devices for ONVIF check failed", zap.Error(err))
			return
		}

		var wait sync.WaitGroup
		for _, item := range devices {
			item := item
			wait.Add(1)
			go func() {
				defer wait.Done()
				deviceID, err := getDeviceInformation(ctx, item, timeout)
				status := "online"
				if err != nil {
					status = "offline"
					deviceID = ""
				}
				if updateErr := repo.UpdateProbeResult(ctx, item.UUID, deviceID, status); updateErr != nil {
					log.Error("save ONVIF device status failed", zap.String("deviceUuid", item.UUID), zap.Error(updateErr))
				}
			}()
		}
		wait.Wait()
	}

	check()
	ticker := time.NewTicker(onlineCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check()
		}
	}
}

// getDeviceInformation 直接使用用户指定的 ONVIF GetDeviceInformation：成功即在线，序列号即 deviceId。
func getDeviceInformation(ctx context.Context, item ProbeDevice, timeout time.Duration) (string, error) {
	requestContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	device, err := onvif.NewDevice(onvif.DeviceParams{
		Xaddr:      net.JoinHostPort(item.IP, strconv.Itoa(item.Port)),
		Username:   item.UserName,
		Password:   item.Password,
		HttpClient: &http.Client{Timeout: timeout},
	})
	if err != nil {
		return "", err
	}
	response, err := device.CallMethod(onvifdevice.GetDeviceInformation{})
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("GetDeviceInformation HTTP %d", response.StatusCode)
	}
	var envelope struct {
		Body struct {
			Info onvifdevice.GetDeviceInformationResponse `xml:"GetDeviceInformationResponse"`
		} `xml:"Body"`
	}
	if err := xml.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return "", err
	}
	if err := requestContext.Err(); err != nil {
		return "", err
	}
	info := envelope.Body.Info
	return strings.TrimSpace(info.SerialNumber), nil
}
