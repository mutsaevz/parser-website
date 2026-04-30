package httpdelivery

import (
	"encoding/json"
	"net/http"
	"time"

	"datamining-test/internal/config"
)

type Healthchecker interface {
	Healthcheck() (int, error)
	ProxyCount() int
}

type Runner interface {
	RunOnce(config.Config) error
}

func RunServer(cfg config.Config, checker Healthchecker, runner Runner) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		alive, err := checker.Healthcheck()
		status := http.StatusOK
		if err != nil || alive == 0 {
			status = http.StatusServiceUnavailable
		}
		resp := map[string]any{
			"status":        map[bool]string{true: "ok", false: "degraded"}[status == http.StatusOK],
			"proxies_alive": alive,
			"proxies_total": checker.ProxyCount(),
		}
		if err != nil {
			resp["error"] = err.Error()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(resp)
	})

	mux.HandleFunc("/scrape", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := runner.RunOnce(cfg); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "ok",
			"out":    cfg.OutPath,
			"format": cfg.Format,
		})
	})

	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return server.ListenAndServe()
}
