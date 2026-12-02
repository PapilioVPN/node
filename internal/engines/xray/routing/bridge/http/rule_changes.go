package http

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/services"
	"github.com/go-chi/chi/v5"
)

func addRule(service *services.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var body struct {
			Rule           json.RawMessage `json:"rule"`
			Mode           domain.RuleMode `json:"mode"`
			ConfirmReplace bool            `json:"confirm_replace"`
		}
		if !decodeJSON(w, r, &body) {
			writeError(w, domain.ErrInvalid)
			return
		}
		change := domain.RuleChange{Source: body.Rule, Mode: body.Mode, ConfirmReplace: body.ConfirmReplace}
		if err := service.AddRoutingRule(r.Context(), chi.URLParam(r, "id"), change); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func removeRule(service *services.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(values["tag"]) != 1 {
			writeError(w, domain.ErrInvalid)
			return
		}
		if err := service.RemoveRoutingRule(r.Context(), chi.URLParam(r, "id"), values.Get("tag")); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
