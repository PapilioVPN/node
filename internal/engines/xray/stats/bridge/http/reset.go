package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	instancesdomain "github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
	traffic "github.com/PapilioVPN/node/internal/engines/xray/usage/services"
	"github.com/go-chi/chi/v5"
)

func resetTraffic(service *traffic.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(values["name"]) != 1 || len(values["direction"]) != 1 || (r.Body != nil && r.Body != http.NoBody) {
			writeResetError(w, domain.ErrInvalid)
			return
		}
		result, err := service.Reset(r.Context(), domain.Counter{
			ID: chi.URLParam(r, "id"), Scope: domain.Scope(chi.URLParam(r, "scope")),
			Name: values.Get("name"), Direction: domain.Direction(values.Get("direction")),
		})
		if err != nil {
			writeResetError(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(struct {
			PreviousBytes int64 `json:"previous_bytes"`
		}{result})
	}
}

func resetTrafficPair(service *traffic.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(values["name"]) != 1 || values.Has("direction") || (r.Body != nil && r.Body != http.NoBody) {
			writeResetError(w, domain.ErrInvalid)
			return
		}
		result, err := service.ResetPair(r.Context(), domain.CounterPair{
			ID: chi.URLParam(r, "id"), Scope: domain.Scope(chi.URLParam(r, "scope")), Name: values.Get("name"),
		})
		if err != nil {
			if result.Uplink.Effect == "" {
				writeResetError(w, err)
				return
			}
			code := http.StatusConflict
			if errors.Is(err, domain.ErrResetUnknown) {
				code = http.StatusBadGateway
			}
			w.WriteHeader(code)
		}
		_ = json.NewEncoder(w).Encode(struct {
			Uplink   directionReset `json:"uplink"`
			Downlink directionReset `json:"downlink"`
		}{directionResponse(&result.Uplink), directionResponse(&result.Downlink)})
	}
}

type directionReset struct {
	Effect        domain.ResetEffect `json:"effect"`
	PreviousBytes *int64             `json:"previous_bytes,omitempty"`
}

func directionResponse(result *domain.DirectionReset) directionReset {
	reply := directionReset{Effect: result.Effect}
	if result.Effect == domain.ResetAcknowledged {
		reply.PreviousBytes = &result.PreviousBytes
	}
	return reply
}

func writeResetError(w http.ResponseWriter, err error) {
	code, effect, message := http.StatusServiceUnavailable, "not_applied", domain.ErrUnavailable.Error()
	switch {
	case errors.Is(err, domain.ErrResetUnknown):
		code, effect, message = http.StatusBadGateway, "unknown", domain.ErrResetUnknown.Error()
	case errors.Is(err, domain.ErrResetDisabled):
		code, message = http.StatusForbidden, domain.ErrResetDisabled.Error()
	case errors.Is(err, instancesdomain.ErrNotFound):
		code, message = http.StatusNotFound, instancesdomain.ErrNotFound.Error()
	case errors.Is(err, domain.ErrNotFound):
		code, message = http.StatusNotFound, domain.ErrNotFound.Error()
	case errors.Is(err, domain.ErrInvalid):
		code, message = http.StatusBadRequest, domain.ErrInvalid.Error()
	case errors.Is(err, domain.ErrTooLarge):
		code, message = http.StatusUnprocessableEntity, domain.ErrTooLarge.Error()
	case errors.Is(err, domain.ErrResetBusy):
		code, message = http.StatusTooManyRequests, domain.ErrResetBusy.Error()
	case errors.Is(err, context.DeadlineExceeded):
		code, message = http.StatusGatewayTimeout, context.DeadlineExceeded.Error()
	case errors.Is(err, context.Canceled):
		code, message = http.StatusRequestTimeout, context.Canceled.Error()
	}
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(struct {
		Effect  string `json:"effect"`
		Message string `json:"message"`
	}{effect, message})
}
