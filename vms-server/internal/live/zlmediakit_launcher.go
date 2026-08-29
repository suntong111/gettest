package live

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// MediaURLProvider 由原生RTSP媒体会话提供AI输入和输出地址。
type MediaURLProvider interface {
	MediaURLs() (inputRTSPURL, outputRTSPURL string)
}

// ZLMediaKitLauncher 通过live-server1兼容控制层管理ZLM代理，不接触ZLM secret。
type ZLMediaKitLauncher struct {
	endpoint string
	client   *http.Client
}

func NewZLMediaKitLauncher(controlBase string, timeout time.Duration) *ZLMediaKitLauncher {
	return &ZLMediaKitLauncher{
		endpoint: strings.TrimRight(strings.TrimSpace(controlBase), "/") + "/control/pull",
		client:   &http.Client{Timeout: timeout},
	}
}

func (l *ZLMediaKitLauncher) Start(spec StartSpec) (Process, error) {
	payload := struct {
		App  string `json:"app"`
		Name string `json:"name"`
		URL  string `json:"url"`
	}{App: "live", Name: spec.StreamName, URL: spec.SourceURL}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, ErrMediaStart
	}
	request, err := http.NewRequest(http.MethodPost, l.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, ErrMediaStart
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := l.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: media controller unavailable", ErrMediaUnavailable)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return nil, fmt.Errorf("%w: media controller status %d", ErrMediaStart, response.StatusCode)
	}
	var result struct {
		InputRTSPURL string `json:"inputRtspUrl"`
		RTMPURL      string `json:"rtmpUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&result); err != nil || result.InputRTSPURL == "" {
		return nil, fmt.Errorf("%w: invalid media controller response", ErrMediaStart)
	}
	output := ""
	if spec.AIModel != "" {
		prefix := strings.TrimSuffix(result.InputRTSPURL, spec.StreamName)
		output = prefix + "ai-" + spec.StreamName
	}
	return &controllerProcess{
		endpoint: l.endpoint, client: l.client, app: "live", stream: spec.StreamName,
		inputRTSPURL: result.InputRTSPURL, outputRTSPURL: output, done: make(chan error, 1),
	}, nil
}

type controllerProcess struct {
	endpoint      string
	client        *http.Client
	app           string
	stream        string
	inputRTSPURL  string
	outputRTSPURL string
	done          chan error
	stopOnce      sync.Once
}

func (p *controllerProcess) MediaURLs() (string, string) { return p.inputRTSPURL, p.outputRTSPURL }
func (p *controllerProcess) Done() <-chan error          { return p.done }

func (p *controllerProcess) Stop() error {
	var stopErr error
	p.stopOnce.Do(func() {
		body, err := json.Marshal(struct {
			App  string `json:"app"`
			Name string `json:"name"`
		}{App: p.app, Name: p.stream})
		if err != nil {
			stopErr = err
			return
		}
		request, err := http.NewRequestWithContext(context.Background(), http.MethodDelete, p.endpoint, bytes.NewReader(body))
		if err != nil {
			stopErr = err
			return
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := p.client.Do(request)
		if err != nil {
			stopErr = err
		} else {
			_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
			response.Body.Close()
			if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusNotFound {
				stopErr = fmt.Errorf("media controller stop status %d", response.StatusCode)
			}
		}
		p.done <- stopErr
		close(p.done)
	})
	return stopErr
}

var _ Launcher = (*ZLMediaKitLauncher)(nil)
var _ Process = (*controllerProcess)(nil)
var _ MediaURLProvider = (*controllerProcess)(nil)
