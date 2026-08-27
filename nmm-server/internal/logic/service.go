// Package logic 实现语音文件持久化和双 IP 网络监测业务。
package logic

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"webmims-nmm/internal/config"
	"webmims-nmm/internal/model"
)

// Service 汇总 NMM 的可维护业务逻辑。
type Service struct {
	mu       sync.RWMutex
	dataDir  string
	metaPath string
	files    []model.VoiceFile
	logger   *log.Logger
}

// New 创建服务并恢复语音文件元数据。
func New(dataDir string, logger *log.Logger) (*Service, error) {
	voiceDir := filepath.Join(dataDir, "voice")
	if err := os.MkdirAll(voiceDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建语音目录失败: %w", err)
	}
	s := &Service{dataDir: voiceDir, metaPath: filepath.Join(dataDir, "voicefiles.json"), logger: logger}
	body, err := os.ReadFile(s.metaPath)
	if err == nil {
		if err := json.Unmarshal(body, &s.files); err != nil {
			return nil, fmt.Errorf("读取语音元数据失败: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取语音元数据失败: %w", err)
	}
	return s, nil
}

// ListVoiceFiles 返回按创建时间倒序排列的文件快照。
func (s *Service) ListVoiceFiles() []model.VoiceFile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := append([]model.VoiceFile(nil), s.files...)
	sort.SliceStable(result, func(i, j int) bool { return result[i].CreateTime > result[j].CreateTime })
	return result
}

// SaveVoiceFile 保存上传的 PCM 文件并持久化元数据。
func (s *Service) SaveVoiceFile(desc string, source io.Reader, maxBytes int64) (model.VoiceFile, error) {
	id, err := newID()
	if err != nil {
		return model.VoiceFile{}, err
	}
	target := filepath.Join(s.dataDir, id)
	file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return model.VoiceFile{}, err
	}
	written, copyErr := io.Copy(file, io.LimitReader(source, maxBytes+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil || written > maxBytes {
		_ = os.Remove(target)
		if written > maxBytes {
			return model.VoiceFile{}, fmt.Errorf("文件超过 %d 字节", maxBytes)
		}
		return model.VoiceFile{}, errors.Join(copyErr, closeErr)
	}
	item := model.VoiceFile{FileName: id, Desc: filepath.Base(desc), CreateTime: time.Now().Format("2006-01-02 15:04:05")}
	s.mu.Lock()
	s.files = append(s.files, item)
	err = s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		_ = os.Remove(target)
		return model.VoiceFile{}, err
	}
	return item, nil
}

// DeleteVoiceFile 删除指定文件及其元数据；不存在时保持原程序的幂等行为。
func (s *Service) DeleteVoiceFile(id string) error {
	if id == "" || filepath.Base(id) != id {
		return fmt.Errorf("fileId is invalid")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := s.files[:0]
	for _, item := range s.files {
		if item.FileName != id {
			filtered = append(filtered, item)
		}
	}
	s.files = filtered
	if err := os.Remove(filepath.Join(s.dataDir, id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.persistLocked()
}

// StartMonitor 启动可选的 `s_mims_standby_ip` 双 IP 存活监测循环。
func (s *Service) StartMonitor(ctx context.Context, cfg config.Monitor) error {
	if !cfg.Enabled {
		s.logger.Printf("双 IP 监测未启用")
		return nil
	}
	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		return fmt.Errorf("打开 MySQL 失败: %w", err)
	}
	go func() {
		defer db.Close()
		ticker := time.NewTicker(time.Duration(cfg.IntervalSeconds) * time.Second)
		defer ticker.Stop()
		for {
			s.monitorOnce(ctx, db, cfg.PingTimeoutSeconds)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return nil
}

// monitorOnce 执行一次双 IP 读取、探测和 active 字段更新。
func (s *Service) monitorOnce(ctx context.Context, db *sql.DB, timeout int) {
	rows, err := db.QueryContext(ctx, "SELECT uuid,COALESCE(ip1,''),COALESCE(ip2,''),COALESCE(active,0) FROM s_mims_standby_ip")
	if err != nil {
		s.logger.Printf("读取双 IP 配置失败: %v", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var item model.StandbyIP
		if err := rows.Scan(&item.UUID, &item.IP1, &item.IP2, &item.Active); err != nil {
			s.logger.Printf("解析双 IP 配置失败: %v", err)
			continue
		}
		active := 0
		if ping(ctx, item.IP1, timeout) {
			active = 1
		} else if ping(ctx, item.IP2, timeout) {
			active = 2
		}
		if active != item.Active {
			if _, err := db.ExecContext(ctx, "UPDATE s_mims_standby_ip SET active=? WHERE uuid=?", active, item.UUID); err != nil {
				s.logger.Printf("更新双 IP active 失败 uuid=%s: %v", item.UUID, err)
			}
		}
	}
}

// ping 使用系统 ping 探测单个 IP，不接受额外参数，避免命令注入。
func ping(ctx context.Context, ip string, timeout int) bool {
	ip = strings.TrimSpace(ip)
	if ip == "" || strings.ContainsAny(ip, " \t\r\n") {
		return false
	}
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout+1)*time.Second)
	defer cancel()
	return exec.CommandContext(probeCtx, "ping", "-c", "1", "-W", fmt.Sprint(timeout), ip).Run() == nil
}

// persistLocked 在持锁状态下原子写入语音文件元数据。
func (s *Service) persistLocked() error {
	body, err := json.MarshalIndent(s.files, "", "  ")
	if err != nil {
		return err
	}
	temp := s.metaPath + ".tmp"
	if err := os.WriteFile(temp, body, 0o640); err != nil {
		return err
	}
	return os.Rename(temp, s.metaPath)
}

// newID 生成与原服务用途一致的不可预测文件标识。
func newID() (string, error) {
	data := make([]byte, 16)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(data), nil
}
