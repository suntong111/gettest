package hardwareextension

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"strings"
)

// Logic 负责传感器查询参数和电池配置边界校验。
type Logic struct{ repo *Repository }

// NewLogic 创建外部硬件扩展业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo} }

// DetectorList 返回现有传感器表清单，空表时返回空数组。
func (l *Logic) DetectorList(ctx context.Context) (DetectorListResult, error) {
	items, err := l.repo.ListDetectors(ctx)
	return DetectorListResult{List: items}, err
}

// BatteryStatus 在真实读状态协议缺失时保持安全失败，禁止返回数据库模拟快照冒充实时采集。
func (l *Logic) BatteryStatus(_ context.Context, deviceUUID string) (BatteryStatus, error) {
	deviceUUID = strings.TrimSpace(deviceUUID)
	if deviceUUID == "" || len(deviceUUID) > 64 {
		return BatteryStatus{}, ErrInvalidParameter
	}
	return BatteryStatus{}, ErrProtocolMissing
}

// RejectBatteryDischarge 将未下发的请求写入专用审计表，然后返回协议缺失错误。
// 该方法不建立TCP连接，也不发送任何可能触发现场放电的字节。
func (l *Logic) RejectBatteryDischarge(ctx context.Context, input BatteryDischargeRequest, requestedBy string) error {
	input.DeviceUUID = strings.TrimSpace(input.DeviceUUID)
	input.ApprovalNo = strings.TrimSpace(input.ApprovalNo)
	if input.DeviceUUID == "" || len(input.DeviceUUID) > 64 || len(input.ApprovalNo) > 128 {
		return ErrInvalidParameter
	}
	batteryUUID, err := l.repo.FindBatteryUUIDByDeviceUUID(ctx, input.DeviceUUID)
	if err != nil {
		return err
	}
	requestID, err := newUUID()
	if err != nil {
		return err
	}
	digest := sha256.Sum256([]byte(input.DeviceUUID + "|" + input.ApprovalNo + "|fangDian"))
	err = l.repo.InsertBatteryCommandAudit(ctx, BatteryCommandAudit{
		RequestID: requestID, BatteryUUID: batteryUUID, DeviceUUID: input.DeviceUUID,
		CommandType: "fangDian", State: "rejected_protocol_missing", RequestedBy: requestedBy,
		ApprovalNo: input.ApprovalNo, ResultCode: "PROTOCOL_MISSING",
		ResultMessage: ErrProtocolMissing.Error(), PayloadHash: hex.EncodeToString(digest[:]),
	})
	if err != nil {
		return ErrAuditFailed
	}
	return ErrProtocolMissing
}

// Detector 按 UUID 返回数据库快照；该方法本身不直连传感器。
func (l *Logic) Detector(ctx context.Context, uuid string) (Detector, error) {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" || len(uuid) > 64 {
		return Detector{}, ErrInvalidParameter
	}
	return l.repo.FindDetector(ctx, uuid)
}

// BatteryConfig 按摄像机 IP 查询真实配置，未配置时保持前端需要的空对象语义。
func (l *Logic) BatteryConfig(ctx context.Context, deviceIP string) (BatteryConfig, error) {
	deviceIP = strings.TrimSpace(deviceIP)
	if net.ParseIP(deviceIP) == nil {
		return BatteryConfig{}, ErrInvalidParameter
	}
	return l.repo.FindBatteryByDeviceIP(ctx, deviceIP)
}

// SaveBatteryConfig 校验并保存配置，但不会启动尚无协议依据的采集器。
func (l *Logic) SaveBatteryConfig(ctx context.Context, item BatteryConfig) error {
	item.DeviceIP = strings.TrimSpace(item.DeviceIP)
	item.BatteryIP = strings.TrimSpace(item.BatteryIP)
	item.BatteryID = strings.TrimSpace(item.BatteryID)
	item.BatteryType = strings.TrimSpace(item.BatteryType)
	if net.ParseIP(item.DeviceIP) == nil || net.ParseIP(item.BatteryIP) == nil ||
		item.BatteryPort < 1 || item.BatteryPort > 65535 || item.BatteryBPS < 0 ||
		item.DischargeCycle < 0 || len(item.BatteryID) > 255 || len(item.BatteryType) > 255 {
		return ErrInvalidParameter
	}
	uuid, err := newUUID()
	if err != nil {
		return err
	}
	item.UUID = uuid
	return l.repo.SaveBattery(ctx, item)
}

// DeleteBatteryConfig 删除电池配置，不执行放电或其他硬件动作。
func (l *Logic) DeleteBatteryConfig(ctx context.Context, uuid string) error {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" || len(uuid) > 64 {
		return ErrInvalidParameter
	}
	return l.repo.DeleteBattery(ctx, uuid)
}

// newUUID 生成32位随机配置主键，避免依赖数据库自增规则。
func newUUID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}
