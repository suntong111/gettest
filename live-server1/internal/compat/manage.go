package compat

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"webmims-live-zlm/internal/control"
)

type ManageHandler struct{ controller *control.Controller }

func NewManageHandler(controller *control.Controller) http.Handler {
	handler := &ManageHandler{controller: controller}
	mux := http.NewServeMux()
	mux.HandleFunc("/stat/livestat", handler.liveStat)
	mux.HandleFunc("/control/pull", handler.pull)
	mux.HandleFunc("/control/push", handler.push)
	return mux
}

type proxyRequest struct {
	App  string `json:"app"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (h *ManageHandler) pull(w http.ResponseWriter, r *http.Request) {
	request, operation, err := bindControlRequest(r)
	if err != nil {
		http.Error(w, "control parameter error", http.StatusBadRequest)
		return
	}
	switch operation {
	case "start":
		result, err := h.controller.Open(r.Context(), request.App, request.Name, request.URL)
		if err != nil {
			writeControlError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	case "stop":
		if err := h.controller.Close(r.Context(), request.App, request.Name); err != nil {
			writeControlError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "stopped"})
	}
}

func (h *ManageHandler) push(w http.ResponseWriter, r *http.Request) {
	request, operation, err := bindControlRequest(r)
	if err != nil {
		http.Error(w, "control parameter error", http.StatusBadRequest)
		return
	}
	if operation == "start" {
		err = h.controller.StartPush(r.Context(), request.App, request.Name, request.URL)
	} else {
		err = h.controller.StopPush(r.Context(), request.App, request.Name)
	}
	if err != nil {
		writeControlError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": map[bool]string{true: "started", false: "stopped"}[operation == "start"]})
}

func (h *ManageHandler) liveStat(w http.ResponseWriter, r *http.Request) {
	media, err := h.controller.List(r.Context())
	if err != nil {
		http.Error(w, "media status unavailable", http.StatusBadGateway)
		return
	}
	room := strings.TrimSpace(r.URL.Query().Get("room"))
	type publisher struct {
		Key        string `json:"key"`
		URL        string `json:"url"`
		Clients    int    `json:"clients"`
		StreamID   uint32 `json:"streamId"`
		VideoBytes uint64 `json:"videoBytes"`
		VideoSpeed uint64 `json:"videoSpeed"`
		AudioBytes uint64 `json:"audioBytes"`
		AudioSpeed uint64 `json:"audioSpeed"`
	}
	result := struct {
		Publishers []publisher `json:"publishers"`
		Players    []any       `json:"players"`
	}{Publishers: make([]publisher, 0), Players: make([]any, 0)}
	for _, item := range media {
		key := item.App + "/" + item.Stream
		if room != "" && room != key {
			continue
		}
		clients := item.TotalReaderCount + 1
		if clients < 1 {
			clients = 1
		}
		result.Publishers = append(result.Publishers, publisher{Key: key, URL: key, Clients: clients, VideoSpeed: uint64(max64(item.BytesSpeed, 0))})
	}
	writeJSON(w, http.StatusOK, result)
}

func bindControlRequest(r *http.Request) (proxyRequest, string, error) {
	request := proxyRequest{}
	operation := ""
	if r.Method == http.MethodPost || r.Method == http.MethodDelete {
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&request); err != nil {
			return request, operation, err
		}
		if r.Method == http.MethodPost {
			operation = "start"
		} else {
			operation = "stop"
		}
	} else if r.Method == http.MethodGet {
		operation = r.URL.Query().Get("oper")
		request = proxyRequest{App: r.URL.Query().Get("app"), Name: r.URL.Query().Get("name"), URL: r.URL.Query().Get("url")}
	} else {
		return request, operation, errors.New("method not allowed")
	}
	if operation != "start" && operation != "stop" || request.App == "" || request.Name == "" || (operation == "start" && request.URL == "") {
		return request, operation, control.ErrInvalid
	}
	return request, operation, nil
}

func writeControlError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, control.ErrInvalid):
		http.Error(w, "control parameter error", http.StatusBadRequest)
	case errors.Is(err, control.ErrConflict):
		http.Error(w, "stream conflict", http.StatusConflict)
	case errors.Is(err, control.ErrMissing):
		http.Error(w, "session not found", http.StatusNotFound)
	default:
		http.Error(w, "media control failed", http.StatusBadGateway)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func max64(value, floor int64) int64 {
	if value < floor {
		return floor
	}
	return value
}
