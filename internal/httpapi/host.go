package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/PapilioVPN/node/internal/hoststats"
)

func Handler(s *hoststats.Sampler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/host/stats", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(s.Latest())
	})
	return mux
}
