package compat

import (
	"fmt"
	"net/http"
)

func NewAdminHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/zms/debug/test", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("level") == "version" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `"BuildTime:runtime,Version:zlmediakit-compatible/v1.0,StartTime:runtime"`)
		}
	})
	mux.HandleFunc("/zms/debug/log", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || (r.URL.Query().Get("level") != "debug" && r.URL.Query().Get("level") != "info") {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/zms/debug/release", func(w http.ResponseWriter, r *http.Request) {
		model := r.URL.Query().Get("model")
		if r.Method != http.MethodPut || (model != "normal" && model != "release") {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	return mux
}
