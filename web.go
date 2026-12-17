package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type diagnoseRequest struct {
	Stages []Stage `json:"stages"`
	Etapas []Stage `json:"etapas"`
}

// parseStages accepts {"stages":[...]}, {"etapas":[...]} or a bare array.
func parseStages(raw []byte) ([]Stage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var stages []Stage
		if err := json.Unmarshal(trimmed, &stages); err != nil {
			return nil, err
		}
		return stages, nil
	}
	var req diagnoseRequest
	if err := json.Unmarshal(trimmed, &req); err != nil {
		return nil, err
	}
	if len(req.Stages) > 0 {
		return req.Stages, nil
	}
	return req.Etapas, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1216", "porta": 12160})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := Diagnose(DemoStages())
		writeJSON(w, 200, s)
	})
	mux.HandleFunc("/api/diagnose", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(http.MaxBytesReader(w, r.Body, 1<<20)); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid body"})
			return
		}
		stages, err := parseStages(buf.Bytes())
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		s, err := Diagnose(stages)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s)
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1216 Logistics Consultant at http://127.0.0.1:12160")
	return http.ListenAndServe("127.0.0.1:12160", handler())
}
