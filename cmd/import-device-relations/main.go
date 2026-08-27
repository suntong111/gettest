package main

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"time"

	"go.uber.org/zap"
	"webmims-api/config"
	"webmims-api/internal/database"
	"webmims-api/internal/logger"
)

type payload struct {
	DeviceInfoList []deviceRelation `json:"deviceInfoList"`
}

type deviceRelation struct {
	UUID      string `json:"uuid"`
	PlaceID   string `json:"placeId"`
	PlaceName string `json:"placeName"`
	JobUUID   string `json:"jobUuId"`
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

	places := make(map[string]string)
	jobs := make([]deviceRelation, 0)
	for _, row := range data.DeviceInfoList {
		if row.PlaceID != "" && row.PlaceName != "" {
			if existing, ok := places[row.PlaceID]; ok && existing != row.PlaceName {
				log.Fatal("one placeId maps to multiple names", zap.String("placeId", row.PlaceID), zap.String("first", existing), zap.String("second", row.PlaceName))
			}
			places[row.PlaceID] = row.PlaceName
		}
		if row.JobUUID != "" {
			jobs = append(jobs, row)
		}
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

	for placeID, name := range places {
		if _, err := tx.ExecContext(ctx, "INSERT INTO bss_place (placeId, name) VALUES (?, ?)", placeID, name); err != nil {
			tx.Rollback()
			log.Fatal("insert place failed; transaction rolled back", zap.String("placeId", placeID), zap.Error(err))
		}
	}
	for _, job := range jobs {
		if _, err := tx.ExecContext(ctx, "INSERT INTO s_mims_behavior_job (uuid, deviceUuid) VALUES (?, ?)", job.JobUUID, job.UUID); err != nil {
			tx.Rollback()
			log.Fatal("insert behavior job failed; transaction rolled back", zap.String("jobUuid", job.JobUUID), zap.String("deviceUuid", job.UUID), zap.Error(err))
		}
	}
	if err := tx.Commit(); err != nil {
		log.Fatal("commit relation import failed", zap.Error(err))
	}
	log.Info("device relation import completed", zap.Int("places", len(places)), zap.Int("jobs", len(jobs)))
}
