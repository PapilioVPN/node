// Package http exposes Xray runtime statistics over Node's HTTP API.
package http

import (
	runtime "github.com/PapilioVPN/node/internal/engines/xray/stats/services"
	"github.com/go-chi/chi/v5"
)

func Register(router chi.Router, service *runtime.Service) {
	router.Get("/v1/xray/instances/{id}/stats/runtime", getRuntimeStats(service))
}
