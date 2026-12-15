package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/PapilioVPN/node/v2/internal/engines"
	"github.com/PapilioVPN/node/v2/internal/hostinfo"
	"github.com/PapilioVPN/node/v2/internal/hoststats"
	"github.com/PapilioVPN/node/v2/internal/maint"
)

func Handler(s *hoststats.Sampler, manager *engines.Manager, version, geoIPDir string, store *maint.Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/host/stats", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.Latest())
	})
	mux.HandleFunc("GET /v1/host/health", func(w http.ResponseWriter, _ *http.Request) {
		health := s.Health(version)
		status := http.StatusOK
		if !health.Ready {
			status = http.StatusServiceUnavailable
		}
		writeJSON(w, status, health)
	})
	mux.HandleFunc("GET /v1/host/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, hostinfo.Read(r.Context(), version))
	})
	mux.HandleFunc("GET /v1/host/engines", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, manager.Status(r.Context()))
	})
	registerGeoIP(mux, geoIPDir)
	registerMaint(mux, store)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
