package systemset

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"io"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Logic 负责系统设置字段校验、旧中文解码和 Excel 导入规则。
type Logic struct{ repo *Repository }

// NewLogic 创建系统设置业务层。
func NewLogic(repo *Repository) *Logic { return &Logic{repo: repo} }

// GetHeadTail 返回数据库真实机头机尾配置；空表返回空对象。
func (l *Logic) GetHeadTail(ctx context.Context) (HeadTailConfig, error) {
	return l.repo.GetHeadTail(ctx)
}

// SaveHeadTail 校验设备、码流和轮询时间后保存单例配置。
func (l *Logic) SaveHeadTail(ctx context.Context, v HeadTailConfig) (string, error) {
	v.HeadDeviceUUID = strings.TrimSpace(v.HeadDeviceUUID)
	v.TailDeviceUUID = strings.TrimSpace(v.TailDeviceUUID)
	v.HeadSubType = strings.TrimSpace(v.HeadSubType)
	v.TailSubType = strings.TrimSpace(v.TailSubType)
	v.UUID = strings.TrimSpace(v.UUID)
	if utf8.RuneCountInString(v.UUID) > 64 || v.HeadDeviceUUID == "" || v.TailDeviceUUID == "" || !validSubType(v.HeadSubType) || !validSubType(v.TailSubType) || v.PollInterval < 1 || v.PollInterval > 86400 {
		return "", ErrInvalidParameter
	}
	for _, id := range []string{v.HeadDeviceUUID, v.TailDeviceUUID} {
		ok, err := l.repo.DeviceExists(ctx, id)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrInvalidParameter
		}
	}
	return l.repo.SaveHeadTail(ctx, v)
}

// GetPositionSwitch 返回相机定位开关真实配置。
func (l *Logic) GetPositionSwitch(ctx context.Context) (PositionSwitchConfig, error) {
	return l.repo.GetPositionSwitch(ctx)
}

// SavePositionSwitch 校验开关、端口、预置位和方向后保存。
func (l *Logic) SavePositionSwitch(ctx context.Context, v PositionSwitchConfig) error {
	if v.PositionListenPort < 0 || v.PositionListenPort > 65535 || v.FreePreset < 0 || !zeroOrOne(v.AutoSwitch) || !zeroOrOne(v.BackSpragEnable) || !zeroOrOne(v.WorkingDirection) {
		return ErrInvalidParameter
	}
	return l.repo.SavePositionSwitch(ctx, v)
}

// GetCompany 返回解码旧 uXXXX 格式后的企业信息。
func (l *Logic) GetCompany(ctx context.Context) (CompanyInfo, error) {
	v, err := l.repo.GetCompany(ctx)
	if err != nil {
		return v, err
	}
	v.Name = decodeLegacy(v.Name)
	v.Address = decodeLegacy(v.Address)
	v.Person = decodeLegacy(v.Person)
	v.Overview = decodeLegacy(v.Overview)
	return v, nil
}

// SaveCompany 按数据库 varchar 长度校验并保存企业信息。
func (l *Logic) SaveCompany(ctx context.Context, v CompanyInfo) error {
	v.Name = strings.TrimSpace(v.Name)
	v.Address = strings.TrimSpace(v.Address)
	v.Code = strings.TrimSpace(v.Code)
	v.Person = strings.TrimSpace(v.Person)
	v.Overview = strings.TrimSpace(v.Overview)
	if v.Name == "" || utf8.RuneCountInString(v.Name) > 128 || utf8.RuneCountInString(v.Address) > 256 || utf8.RuneCountInString(v.Code) > 256 || utf8.RuneCountInString(v.Person) > 128 || utf8.RuneCountInString(v.Overview) > 1024 {
		return ErrInvalidParameter
	}
	return l.repo.SaveCompany(ctx, v)
}

// ListDevicePositions 返回设备位置列表。
func (l *Logic) ListDevicePositions(ctx context.Context) ([]DevicePosition, error) {
	return l.repo.ListDevicePositions(ctx)
}

// ListPositionAnalysis 返回位置分析列表。
func (l *Logic) ListPositionAnalysis(ctx context.Context) ([]PositionAnalysis, error) {
	return l.repo.ListPositionAnalysis(ctx)
}

// ListStandbyIPs 返回备用 IP 列表。
func (l *Logic) ListStandbyIPs(ctx context.Context) ([]StandbyIP, error) {
	return l.repo.ListStandbyIPs(ctx)
}

// ListRelations 返回完整设备关联列表。
func (l *Logic) ListRelations(ctx context.Context) ([]GenericRow, error) {
	return l.repo.ListRelationRows(ctx)
}

// ImportExcel 读取前端上传的 XLSX，并按表头整体替换目标配置表。
func (l *Logic) ImportExcel(ctx context.Context, file multipart.File, header *multipart.FileHeader, kind string) (int, error) {
	if header == nil || file == nil || strings.ToLower(filepath.Ext(header.Filename)) != ".xlsx" || header.Size <= 0 || header.Size > 2*1024*1024 {
		return 0, ErrInvalidParameter
	}
	columns, rows, err := readXLSX(file)
	if err != nil || len(columns) == 0 {
		return 0, ErrInvalidParameter
	}
	table, allowed := importSpec(kind)
	if table == "" {
		return 0, ErrInvalidParameter
	}
	normalized := make([]string, len(columns))
	seen := map[string]bool{}
	for i, name := range columns {
		column := allowed[strings.TrimSpace(name)]
		if column == "" || seen[column] {
			return 0, ErrInvalidParameter
		}
		seen[column] = true
		normalized[i] = column
	}
	data := make([][]any, 0, len(rows))
	for _, row := range rows {
		empty := true
		values := make([]any, len(normalized))
		for i := range normalized {
			value := ""
			if i < len(row) {
				value = strings.TrimSpace(row[i])
			}
			if value != "" {
				empty = false
			}
			values[i] = value
		}
		if !empty {
			data = append(data, values)
		}
	}
	if err := l.repo.ReplaceRows(ctx, table, normalized, data); err != nil {
		return 0, err
	}
	return len(data), nil
}

// validSubType 判断码流类型是否能被现有点播接口识别。
func validSubType(value string) bool { return value == "main" || value == "sub" }

// zeroOrOne 校验数据库整型开关。
func zeroOrOne(value int) bool { return value == 0 || value == 1 }

// decodeLegacy 解码数据库历史遗留的无反斜杠 uXXXX 中文文本。
func decodeLegacy(value string) string {
	for i := 0; i+5 <= len(value); {
		if value[i] == 'u' {
			if n, err := strconv.ParseInt(value[i+1:i+5], 16, 32); err == nil {
				value = value[:i] + string(rune(n)) + value[i+5:]
				i += len(string(rune(n)))
				continue
			}
		}
		i++
	}
	return value
}

// importSpec 返回每种上传接口允许写入的表和中英文表头映射。
func importSpec(kind string) (string, map[string]string) {
	common := func(entries map[string]string) map[string]string {
		for _, v := range entries {
			entries[v] = v
		}
		return entries
	}
	switch kind {
	case "devicePosition":
		return "s_mims_position_device", common(map[string]string{"位置编号": "position", "摄像头": "deviceIp", "摄像头IP": "deviceIp"})
	case "positionAnalysis":
		return "s_mims_position_analysis", common(map[string]string{"位置编号": "position", "分析设备编号": "deviceId"})
	case "standbyIp":
		return "s_mims_standby_ip", common(map[string]string{"IP1": "ip1", "IP2": "ip2", "ONVIF端口1": "onvifPort1", "ONVIF端口2": "onvifPort2", "SDK端口1": "sdkPort1", "SDK端口2": "sdkPort2", "RTSP端口1": "rtspPort1", "RTSP端口2": "rtspPort2", "RTSP地址1": "rtspUrl1", "RTSP地址2": "rtspUrl2", "当前启用": "active"})
	case "positionRelation":
		m := map[string]string{"煤机位置": "position", "左前摄像头": "leftFrontSprag", "左前预置位": "leftFrontSpragPreset", "左后摄像头": "leftBackSprag", "左后预置位": "leftBackSpragPreset"}
		for _, prefix := range []string{"leftFree", "rightFrontSprag", "rightFrontSpragPreset", "rightBackSprag", "rightBackSpragPreset", "rightFree", "leftTrace1", "leftTrace1Preset", "leftTrace2", "leftTrace2Preset", "leftTrace3", "leftTrace3Preset", "leftTrace4", "leftTrace4Preset", "rightTrace1", "rightTrace1Preset", "rightTrace2", "rightTrace2Preset", "rightTrace3", "rightTrace3Preset", "rightTrace4", "rightTrace4Preset", "leftChute1", "leftChute1Preset", "leftChute2", "leftChute2Preset", "leftChute3", "leftChute3Preset", "leftChute4", "leftChute4Preset", "rightChute1", "rightChute1Preset", "rightChute2", "rightChute2Preset", "rightChute3", "rightChute3Preset", "rightChute4", "rightChute4Preset"} {
			m[prefix] = prefix
		}
		return "s_mims_position_relation", common(m)
	}
	return "", nil
}

type sharedStrings struct {
	Items []struct {
		Text string `xml:"t"`
		Runs []struct {
			Text string `xml:"t"`
		} `xml:"r"`
	} `xml:"si"`
}
type worksheet struct {
	Rows []struct {
		Cells []struct {
			Type   string `xml:"t,attr"`
			Value  string `xml:"v"`
			Inline string `xml:"is>t"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}

// readXLSX 使用标准库读取首个工作表的文本值，避免上传内容执行公式。
func readXLSX(reader io.Reader) ([]string, [][]string, error) {
	tmp, err := io.ReadAll(reader)
	if err != nil {
		return nil, nil, err
	}
	zr, err := zip.NewReader(strings.NewReader(string(tmp)), int64(len(tmp)))
	if err != nil {
		return nil, nil, err
	}
	var shared []string
	var sheet []byte
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		if f.Name == "xl/sharedStrings.xml" {
			var s sharedStrings
			if xml.Unmarshal(b, &s) == nil {
				for _, item := range s.Items {
					text := item.Text
					for _, run := range item.Runs {
						text += run.Text
					}
					shared = append(shared, text)
				}
			}
		}
		if f.Name == "xl/worksheets/sheet1.xml" {
			sheet = b
		}
	}
	var ws worksheet
	if len(sheet) == 0 || xml.Unmarshal(sheet, &ws) != nil {
		return nil, nil, ErrInvalidParameter
	}
	rows := [][]string{}
	for _, r := range ws.Rows {
		line := []string{}
		for _, c := range r.Cells {
			v := c.Value
			if c.Type == "s" {
				i, _ := strconv.Atoi(v)
				if i >= 0 && i < len(shared) {
					v = shared[i]
				}
			} else if c.Type == "inlineStr" {
				v = c.Inline
			}
			line = append(line, v)
		}
		rows = append(rows, line)
	}
	if len(rows) == 0 {
		return nil, nil, ErrInvalidParameter
	}
	return rows[0], rows[1:], nil
}
