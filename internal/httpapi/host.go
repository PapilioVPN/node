package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/PapilioVPN/node/internal/engines"
	"github.com/PapilioVPN/node/internal/hostinfo"
	"github.com/PapilioVPN/node/internal/hoststats"
)

type Health struct {
	Version   string    `json:"node_version"`
	Ready     bool      `json:"ready"`
	SampledAt time.Time `json:"sampled_at,omitzero"`
}

func Handler(s *hoststats.Sampler, manager *engines.Manager, version string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/host/stats", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.Latest())
	})
	mux.HandleFunc("GET /v1/host/health", func(w http.ResponseWriter, _ *http.Request) {
		sample := s.Latest()
		ready := sample.Ready && time.Since(sample.SampledAt) <= 5*time.Second
		status := http.StatusOK
		if !ready {
			status = http.StatusServiceUnavailable
		}
		writeJSON(w, status, Health{Version: version, Ready: ready, SampledAt: sample.SampledAt})
	})
	mux.HandleFunc("GET /v1/host/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, hostinfo.Read(r.Context(), version))
	})
	mux.HandleFunc("GET /v1/host/engines", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, manager.Status(r.Context()))
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
