package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// PublisherVerifier 确认live_server已出现目标流，避免仅启动进程就返回假成功。
type PublisherVerifier interface {
	WaitPublished(ctx context.Context, streamName string) error
}

// HTTPPublisherVerifier 轮询原live_server的/stat/livestat接口。
type HTTPPublisherVerifier struct {
	endpoint string
	timeout  time.Duration
	client   *http.Client
}

// NewHTTPPublisherVerifier 创建媒体发布状态验证器。
func NewHTTPPublisherVerifier(endpoint string, timeout time.Duration) *HTTPPublisherVerifier {
	return &HTTPPublisherVerifier{endpoint: strings.TrimSpace(endpoint), timeout: timeout, client: &http.Client{Timeout: 2 * time.Second}}
}

// WaitPublished 等待publisher key等于live/{streamName}，超时明确失败。
func (v *HTTPPublisherVerifier) WaitPublished(ctx context.Context, streamName string) error {
	deadline := time.NewTimer(v.timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		published, err := v.isPublished(ctx, "live/"+streamName)
		if err == nil && published {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w: %v", ErrPublisherTimeout, ctx.Err())
		case <-deadline.C:
			return ErrPublisherTimeout
		case <-ticker.C:
		}
	}
}

// isPublished 读取一次live_server状态，响应内容只解析publisher key。
func (v *HTTPPublisherVerifier) isPublished(ctx context.Context, expectedKey string) (bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, v.endpoint, nil)
	if err != nil {
		return false, err
	}
	response, err := v.client.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("live stat status %d", response.StatusCode)
	}
	var status struct {
		Publishers []struct {
			Key     string `json:"key"`
			Clients int    `json:"clients"`
		} `json:"publishers"`
	}
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil {
		return false, err
	}
	for _, publisher := range status.Publishers {
		if publisher.Key == expectedKey && publisher.Clients > 0 {
			return true, nil
		}
	}
	return false, nil
}

// StartSpec 描述一个外部codec进程的输入、输出和可选AI模型。
type StartSpec struct {
	SessionKey string
	Identity   string
	StreamName string
	SourceURL  string
	OutputURL  string
	AIModel    string
}

// Process 抽象已启动的codec进程。
type Process interface {
	Stop() error
	Done() <-chan error
}

// Launcher 抽象codec启动器，业务测试不需要真正的CUDA环境。
type Launcher interface {
	Start(spec StartSpec) (Process, error)
}

// CommandLauncher 使用无Shell参数数组启动原包同目录的codec二进制。
type CommandLauncher struct {
	binary       string
	startupGrace time.Duration
	log          *zap.Logger
}

// NewCommandLauncher 创建具有快速失败检测的外部进程启动器。
func NewCommandLauncher(binary string, startupGrace time.Duration, log *zap.Logger) *CommandLauncher {
	return &CommandLauncher{binary: binary, startupGrace: startupGrace, log: log}
}

// Start 按原二进制字符串证据生成codec参数，绝不通过Shell拼接摄像机地址。
func (l *CommandLauncher) Start(spec StartSpec) (Process, error) {
	if _, err := os.Stat(l.binary); err != nil {
		return nil, fmt.Errorf("%w: codec binary is not available", ErrCodecUnavailable)
	}
	args := []string{"-rtsp_transport", "tcp", "-i", spec.SourceURL}
	if spec.AIModel == "" {
		args = append(args, "-vcodec", "copy")
	} else {
		args = append(args, "-tune", "zerolatency", "-preset", "ultrafast", "-g", "25", "-c:v", "libx264", "-aimodel", spec.AIModel, "-uuid", spec.Identity)
	}
	args = append(args, "-acodec", "aac", "-ar", "44100", "-strict", "2", "-ac", "1", "-f", "flv", spec.OutputURL)
	command := exec.Command(l.binary, args...)
	nullFile, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: open null output", ErrCodecStart)
	}
	command.Stdout = nullFile
	command.Stderr = nullFile
	if err := command.Start(); err != nil {
		nullFile.Close()
		return nil, fmt.Errorf("%w: start process", ErrCodecStart)
	}
	process := &commandProcess{command: command, output: nullFile, done: make(chan error, 1)}
	go process.wait()
	timer := time.NewTimer(l.startupGrace)
	defer timer.Stop()
	select {
	case waitErr := <-process.done:
		if waitErr == nil {
			waitErr = errors.New("codec exited during startup")
		}
		return nil, fmt.Errorf("%w: %v", ErrCodecStart, waitErr)
	case <-timer.C:
		l.log.Info("codec process started", zap.String("session_key", spec.SessionKey), zap.String("stream_name", spec.StreamName), zap.Bool("analysis", spec.AIModel != ""))
		return process, nil
	}
}

// commandProcess 管理单个codec进程的退出和幂等停止。
type commandProcess struct {
	command  *exec.Cmd
	output   *os.File
	done     chan error
	stopOnce sync.Once
}

// wait 回收子进程并关闭输出文件。
func (p *commandProcess) wait() {
	err := p.command.Wait()
	p.output.Close()
	p.done <- err
	close(p.done)
}

// Done 返回codec退出通知。
func (p *commandProcess) Done() <-chan error { return p.done }

// Stop 先发送中断，超时后强制终止，确保DELETE不会遗留codec进程。
func (p *commandProcess) Stop() error {
	var stopErr error
	p.stopOnce.Do(func() {
		if p.command.Process == nil {
			return
		}
		if err := p.command.Process.Signal(os.Interrupt); err != nil && !errors.Is(err, os.ErrProcessDone) {
			if killErr := p.command.Process.Kill(); killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
				stopErr = killErr
			}
		}
		select {
		case <-p.done:
		case <-time.After(2 * time.Second):
			if err := p.command.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
				stopErr = err
			}
		}
	})
	return stopErr
}
