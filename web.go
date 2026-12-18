package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func reportJSON(r Report) map[string]any {
	metrics := []map[string]string{}
	for _, m := range r.Metrics {
		metrics = append(metrics, map[string]string{"k": m.K, "v": m.V})
	}
	rows := []map[string]string{}
	for _, row := range r.Rows {
		rows = append(rows, map[string]string{"k": row.K, "v": row.V})
	}
	return map[string]any{
		"metrics": metrics,
		"rows":    rows,
		"notes":   r.Notes,
		"hero":    map[string]any{"values": r.HeroValues, "labels": r.HeroLabels},
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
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
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1760","porta":17600}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, reportJSON(Analyze(DemoInput())))
	})
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		writeJSON(w, reportJSON(Analyze(in)))
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1760 Brazilian Jiu-Jitsu Planner at http://127.0.0.1:17600")
	return http.ListenAndServe("127.0.0.1:17600", handler())
}
