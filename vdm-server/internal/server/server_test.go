package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"webmims-vdm/internal/voice"
	"webmims-vdm/internal/ws"
)

func newTestAPI(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	store, err := voice.NewStore(filepath.Join(dir, "voice"), filepath.Join(dir, "voicefiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	hub := ws.NewHub(1 << 20)
	voiceService := voice.NewService(fakeHardware{}, store, hub.Broadcast)
	hub.SetHandlers(voiceService.AttachWebSocket, voiceService.WritePCM, voiceService.DetachWebSocket)
	return NewAPI(store, hub, voiceService, fakePlayback{}, 8<<20, log.New(io.Discard, "", 0))
}

type fakeHardware struct{}

func (fakeHardware) StartVoice(devices []voice.Device, _ func([]byte)) (voice.HardwareVoiceSession, string, error) {
	if len(devices) == 0 {
		return nil, "", io.EOF
	}
	return fakeVoiceSession{}, "g711u", nil
}

type fakeVoiceSession struct{}

func (fakeVoiceSession) WritePCM([]byte) error { return nil }
func (fakeVoiceSession) Close() error          { return nil }

type fakePlayback struct{}

func (fakePlayback) Start(_ voice.PlaybackRequest, id string) (string, error) {
	return "http://127.0.0.1:16663/live/" + id + ".flv", nil
}

func TestVoiceFileLifecycleMatchesOriginalContract(t *testing.T) {
	api := newTestAPI(t)
	var multipartBody bytes.Buffer
	writer := multipart.NewWriter(&multipartBody)
	part, err := writer.CreateFormFile("uploadfile", "alarm.pcm")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte{0, 1, 2, 3})
	_ = writer.Close()
	upload := httptest.NewRequest(http.MethodPost, "/vdm/voicefile", &multipartBody)
	upload.Header.Set("Content-Type", writer.FormDataContentType())
	uploadResponse := httptest.NewRecorder()
	api.ServeHTTP(uploadResponse, upload)
	if uploadResponse.Code != http.StatusOK {
		t.Fatalf("upload status=%d body=%s", uploadResponse.Code, uploadResponse.Body.String())
	}
	var item struct{ FileName, Desc string }
	if err := json.Unmarshal(uploadResponse.Body.Bytes(), &item); err != nil {
		t.Fatal(err)
	}
	if len(item.FileName) != 36 || item.Desc != "alarm.pcm" {
		t.Fatalf("unexpected upload response: %+v", item)
	}
	listResponse := httptest.NewRecorder()
	api.ServeHTTP(listResponse, httptest.NewRequest(http.MethodGet, "/vdm/voicefile", nil))
	if listResponse.Code != http.StatusOK || !strings.Contains(listResponse.Body.String(), item.FileName) {
		t.Fatalf("unexpected list response: %d %s", listResponse.Code, listResponse.Body.String())
	}
	deleteResponse := httptest.NewRecorder()
	api.ServeHTTP(deleteResponse, httptest.NewRequest(http.MethodDelete, "/vdm/voicefile?id="+item.FileName, nil))
	if deleteResponse.Code != http.StatusOK || deleteResponse.Body.Len() != 0 {
		t.Fatalf("unexpected delete response: %d %q", deleteResponse.Code, deleteResponse.Body.String())
	}
}

func TestPlayVoiceAndPlaybackContracts(t *testing.T) {
	api := newTestAPI(t)
	invalidTalk := httptest.NewRequest(http.MethodPost, "/vdm/playvoice", strings.NewReader(`{"method":"talk","device":[]}`))
	invalidTalk.Header.Set("Content-Type", "application/json")
	invalidResponse := httptest.NewRecorder()
	api.ServeHTTP(invalidResponse, invalidTalk)
	if invalidResponse.Code != http.StatusBadRequest || !strings.Contains(invalidResponse.Body.String(), "talk device length  0 is err") {
		t.Fatalf("unexpected talk error: %d %s", invalidResponse.Code, invalidResponse.Body.String())
	}
	broadcast := httptest.NewRequest(http.MethodPost, "/vdm/playvoice", strings.NewReader(`{"method":"broadcast","device":[{"ip":"192.0.2.10","port":8000,"manufactor":"hk"}]}`))
	broadcast.Header.Set("Content-Type", "application/json")
	broadcastResponse := httptest.NewRecorder()
	api.ServeHTTP(broadcastResponse, broadcast)
	if broadcastResponse.Code != http.StatusOK || broadcastResponse.Body.String() != `{"format":"g711u"}` {
		t.Fatalf("unexpected broadcast response: %d %s", broadcastResponse.Code, broadcastResponse.Body.String())
	}
	playback := httptest.NewRequest(http.MethodPost, "/vdm/playback", strings.NewReader(`{}`))
	playback.Header.Set("Content-Type", "application/json")
	playbackResponse := httptest.NewRecorder()
	api.ServeHTTP(playbackResponse, playback)
	if playbackResponse.Code != http.StatusOK || !strings.Contains(playbackResponse.Body.String(), `"url":"http://127.0.0.1:16663/live/`) {
		t.Fatalf("unexpected playback response: %d %s", playbackResponse.Code, playbackResponse.Body.String())
	}
}

func TestKnownUnsupportedMethodReturnsEmpty200(t *testing.T) {
	api := newTestAPI(t)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/vdm/playvoice", strings.NewReader(`{}`)))
	if response.Code != http.StatusOK || response.Body.Len() != 0 {
		t.Fatalf("unexpected compatibility response: %d %q", response.Code, response.Body.String())
	}
}
