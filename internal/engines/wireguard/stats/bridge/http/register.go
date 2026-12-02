// Package http exposes WireGuard statistics over HTTP.
package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/domain"
	traffic "github.com/PapilioVPN/node/internal/engines/wireguard/stats/services"
	"github.com/go-chi/chi/v5"
)

func Register(router chi.Router, service *traffic.Traffic, usage *traffic.Accounting) {
	const path = "/v1/wireguard/interfaces/{name}"
	router.Get(path+"/traffic", linkTraffic(service.GetInterfaceTraffic))
	router.Get(path+"/usage", linkTraffic(service.GetInterfaceUsage))
	router.Post(path+"/usage/resets", linkTraffic(service.ResetInterfaceUsage))
	router.Get(path+"/peers/{key}/traffic", peerTraffic(service.GetPeerTraffic))
	router.Post(path+"/peers/{key}/traffic/resets", peerTraffic(service.ResetPeerTraffic))
	router.Get(path+"/peers/{key}/usage", peerUsage(usage, false))
	router.Post(path+"/peers/{key}/usage/resets", peerUsage(usage, true))
	router.Get(path+"/peers/usage", allPeerUsage(usage, false))
	router.Post(path+"/peers/usage/resets", allPeerUsage(usage, true))
	router.Get(path+"/peers/{key}/activity", peerActivity(usage, false))
	router.Get(path+"/peers/{key}/endpoint-ips", peerActivity(usage, true))
}

func linkTraffic(read func(context.Context, string) (domain.Counters, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		counters, err := read(r.Context(), interfaceName(r))
		writeCounters(w, counters, err)
	}
}

func interfaceName(r *http.Request) string {
	name := chi.URLParam(r, "name")
	if r.URL.RawPath != "" {
		name, _ = url.PathUnescape(name)
	}
	return name
}

func peerTraffic(read func(context.Context, string, []byte) (domain.Counters, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		key, err := peerKey(r)
		if err != nil {
			writeError(w, err)
			return
		}
		counters, err := read(r.Context(), interfaceName(r), key)
		writeCounters(w, counters, err)
	}
}

func peerKey(r *http.Request) ([]byte, error) {
	encoded := chi.URLParam(r, "key")
	if len(encoded) != base64.RawURLEncoding.EncodedLen(32) {
		return nil, domain.ErrInvalidPeerKey
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil {
		return nil, domain.ErrInvalidPeerKey
	}
	return key, nil
}

func writeCounters(w http.ResponseWriter, counters domain.Counters, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		RXBytes uint64 `json:"rx_bytes,string"`
		TXBytes uint64 `json:"tx_bytes,string"`
	}{RXBytes: counters.RXBytes, TXBytes: counters.TXBytes})
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidPeerKey):
		http.Error(w, domain.ErrInvalidPeerKey.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrPeerNotFound), errors.Is(err, interfacesdomain.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrResetCapacity), errors.Is(err, interfacesdomain.ErrBusy):
		http.Error(w, err.Error(), http.StatusTooManyRequests)
	case errors.Is(err, domain.ErrResetDisabled), errors.Is(err, domain.ErrLinkResetDisabled):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "wireguard traffic deadline exceeded", http.StatusGatewayTimeout)
	case errors.Is(err, context.Canceled):
		http.Error(w, "wireguard request canceled", http.StatusRequestTimeout)
	default:
		http.Error(w, "wireguard traffic is unavailable", http.StatusServiceUnavailable)
	}
}
