package protos

import (
	"encoding/json"
)

type DetectionBox struct {
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	W     float32 `json:"w"`
	H     float32 `json:"h"`
	Score float32 `json:"score"`
	Class int     `json:"class"`
}

type DetectionResult struct {
	Image  string         `json:"image"`
	Total  int            `json:"total"`
	DetBox []DetectionBox `json:"data"`
}

type ImsDetectionBox struct {
	X     float32 `json:"X"`
	Y     float32 `json:"Y"`
	W     float32 `json:"W"`
	H     float32 `json:"H"`
	Score float32 `json:"Score"`
	Class int     `json:"Class"`
}

type ImsDetectionResult struct {
	Total  int               `json:"Total"`
	DetBox []ImsDetectionBox `json:"DetBox"`
}

type WsMsg struct {
	Wst  string          `json:"wst"`
	Data DetectionResult `json:"data"`
}

type WsMsgSend struct {
	Wst  string          `json:"wst"`
	Data json.RawMessage `json:"data"`
}
