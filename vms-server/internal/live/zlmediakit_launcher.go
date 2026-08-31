package live

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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
	endpoint       string
	statusEndpoint string
	client         *http.Client
}

func NewZLMediaKitLauncher(controlBase string, timeout time.Duration) *ZLMediaKitLauncher {
	base := strings.TrimRight(strings.TrimSpace(controlBase), "/")
	return &ZLMediaKitLauncher{
		endpoint: base + "/control/pull",
		statusEndpoint: base + "/stat/livestat",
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
		endpoint: l.endpoint, statusEndpoint: l.statusEndpoint, client: l.client, app: "live", stream: spec.StreamName,
		inputRTSPURL: result.InputRTSPURL, outputRTSPURL: output, done: make(chan error, 1),
	}, nil
}

type controllerProcess struct {
	endpoint      string
	statusEndpoint string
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

// Alive 查询指定 app/stream 的真实 publisher，不以 VMS 或 live-server1 内存记录代替媒体状态。
func (p *controllerProcess) Alive(ctx context.Context) (bool, error) {
	statusURL, err := url.Parse(p.statusEndpoint)
	if err != nil {
		return false, err
	}
	query := statusURL.Query()
	query.Set("room", p.app+"/"+p.stream)
	statusURL.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, statusURL.String(), nil)
	if err != nil {
		return false, err
	}
	response, err := p.client.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return false, fmt.Errorf("media status %d", response.StatusCode)
	}
	var result struct {
		Publishers []struct {
			Key string `json:"key"`
		} `json:"publishers"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&result); err != nil {
		return false, err
	}
	wanted := p.app + "/" + p.stream
	for _, publisher := range result.Publishers {
		if publisher.Key == wanted {
			return true, nil
		}
	}
	return false, nil
}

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
