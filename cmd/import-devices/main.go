package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
	"webmims-api/config"
	"webmims-api/internal/database"
	"webmims-api/internal/logger"
)

type payload struct {
	DeviceInfoList []deviceRow `json:"deviceInfoList"`
}

type deviceRow struct {
	UUID, DeviceID, ProtocolType, IP, UserName, Password, DeviceName string
	DeviceType, Manufacturer, VMSURL, Status, NVRIP, NVRPassword     string
	PlaceID, CreateTime, ModifyTime                                  string
	ChannelNum, Port, AnalysisType, NVRChannel, AlarmLevel           int
}

func (d *deviceRow) UnmarshalJSON(data []byte) error {
	type wire struct {
		UUID, DeviceID, ProtocolType, IP, UserName, Password, DeviceName string
		DeviceType, Manufacturer, VMSURL, Status, NVRIP, NVRPassword     string
		PlaceID, CreateTime, ModifyTime                                  string
		ChannelNum, Port, AnalysisType, NVRChannel, AlarmLevel           int
	}
	var v wire
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*d = deviceRow(v)
	return nil
}

func main() {
	input := flag.String("input", "", "path to the JSON payload")
	flag.Parse()
	if *input == "" {
		panic("-input is required")
	}

	log, err := logger.New("development")
	if err != nil {
		panic(err)
	}
	defer log.Sync()
	raw, err := os.ReadFile(*input)
	if err != nil {
		log.Fatal("read import file failed", zap.Error(err))
	}
	var data payload
	if err := json.Unmarshal(raw, &data); err != nil {
		log.Fatal("parse import file failed", zap.Error(err))
	}
	if len(data.DeviceInfoList) == 0 {
		log.Fatal("import file has no devices")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("load config failed", zap.Error(err))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.MySQL)
	if err != nil {
		log.Fatal("connect database failed", zap.Error(err))
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal("begin transaction failed", zap.Error(err))
	}

	const statement = `INSERT INTO s_mims_device
(uuid, deviceId, channelNum, protocolType, ip, port, userName, password,
 deviceName, deviceType, manufacturer, vmsUrl, analysisType, status,
 nvrIp, nvrPassword, nvrChannel, alarmLevel, placeId, createTime, modifyTime)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	for _, row := range data.DeviceInfoList {
		if row.UUID == "" {
			tx.Rollback()
			log.Fatal("device uuid is empty")
		}
		if _, err := tx.ExecContext(ctx, statement,
			row.UUID, row.DeviceID, row.ChannelNum, row.ProtocolType, row.IP, row.Port,
			row.UserName, row.Password, row.DeviceName, row.DeviceType, row.Manufacturer,
			row.VMSURL, row.AnalysisType, row.Status, row.NVRIP, row.NVRPassword,
			row.NVRChannel, row.AlarmLevel, row.PlaceID, row.CreateTime, row.ModifyTime,
		); err != nil {
			tx.Rollback()
			log.Fatal("insert device failed; transaction rolled back", zap.String("uuid", row.UUID), zap.Error(err))
		}
	}
	if err := tx.Commit(); err != nil {
		log.Fatal("commit import failed", zap.Error(err))
	}
	log.Info("device import completed", zap.Int("inserted", len(data.DeviceInfoList)))
	fmt.Printf("inserted=%d\n", len(data.DeviceInfoList))
}
