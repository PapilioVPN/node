// Package http exposes WireGuard interface operations over HTTP.
package http

import (
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	status "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/services"
	peersdomain "github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
	peers "github.com/PapilioVPN/node/internal/engines/wireguard/peers/services"
	traffic "github.com/PapilioVPN/node/internal/engines/wireguard/stats/services"
	"github.com/go-chi/chi/v5"
)

type response struct {
	Name               string                 `json:"name"`
	MTU                uint32                 `json:"mtu"`
	Up                 bool                   `json:"up"`
	AppliedSHA256      string                 `json:"applied_config_sha256,omitempty"`
	Configuration      *configurationResponse `json:"configuration,omitempty"`
	KeepAliveExpiresAt time.Time              `json:"keep_alive_expires_at,omitzero"`
	Recreated          bool                   `json:"recreated,omitempty"`
	NodeVersion        string                 `json:"node_version,omitempty"`
	KernelRelease      string                 `json:"kernel_release,omitempty"`
	ToolsVersion       string                 `json:"wireguard_tools_version,omitempty"`
	InterfaceIndex     int                    `json:"interface_index,omitempty"`
}

type configurationResponse struct {
	PublicKey  []byte         `json:"public_key,omitempty"`
	ListenPort uint16         `json:"listen_port"`
	Addresses  []netip.Prefix `json:"addresses"`
}

func Register(router chi.Router, service *status.Status, peerStats *traffic.Traffic, managed *status.Service, validator *status.Validator, membership *peers.Membership) {
	const path = "/v1/wireguard/interfaces/{name}"
	router.Get(path+"/peers/stats", listPeerStats(peerStats))
	router.Get(path+"/peers", listPeers(membership))
	router.Get(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		includeConfiguration := r.URL.RawQuery != "" && r.URL.Query().Get("include_configuration") == "true"
		result, err := service.GetStatus(r.Context(), interfaceName(r), includeConfiguration)
		if err != nil {
			writeError(w, err)
			return
		}
		writeStatus(w, result)
	})
	router.Post(path+"/config-validations", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		source, err := readConfig(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		issue, err := validator.Check(r.Context(), interfaceName(r), source)
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(struct {
			Valid bool   `json:"valid"`
			Issue string `json:"issue,omitempty"`
		}{Valid: issue == domain.ConfigIssueNone, Issue: issue.Error()})
	})
	if managed == nil {
		return
	}
	registerPeerDelta(router, path+"/peers", managed)
	router.Put(path+"/peers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		source, err := readConfig(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		result, err := managed.SyncPeerSource(r.Context(), interfaceName(r), source, decodePeerSync)
		writePeerDelta(w, result, err)
	})
	router.Put(path+"/execution", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var seconds *uint32
		if r.URL.RawQuery != "" {
			query, err := url.ParseQuery(r.URL.RawQuery)
			if err != nil {
				writeError(w, domain.ErrInvalid)
				return
			}
			if values, ok := query["keep_alive_seconds"]; ok {
				value, err := strconv.ParseUint(values[0], 10, 32)
				if err != nil || len(values) != 1 {
					writeError(w, domain.ErrInvalid)
					return
				}
				seconds = new(uint32(value))
			}
		}
		source, err := readConfig(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		result, err := managed.StartWithLease(r.Context(), interfaceName(r), source, seconds)
		if err != nil {
			writeError(w, err)
			return
		}
		result.Versions = service.Versions()
		writeStatus(w, result)
	})
	router.Delete(path+"/execution", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if err := managed.Stop(r.Context(), interfaceName(r)); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func decodePeerSync(source []byte) ([]peersdomain.Input, bool, error) {
	var body struct {
		Peers     []peersdomain.Input `json:"peers"`
		Reconcile bool                `json:"reconcile"`
	}
	if err := jsonv2.Unmarshal(source, &body, json.DefaultOptionsV1(), jsonv2.RejectUnknownMembers(true)); err != nil || body.Peers == nil {
		return nil, false, peersdomain.ErrInvalid
	}
	return body.Peers, body.Reconcile, nil
}

func readConfig(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	controller := http.NewResponseController(w)
	deadline := time.Now().Add(status.OperationTimeout)
	if requestDeadline, ok := r.Context().Deadline(); ok && requestDeadline.Before(deadline) {
		deadline = requestDeadline
	}
	deadlineSet := controller.SetReadDeadline(deadline) == nil
	source, err := io.ReadAll(http.MaxBytesReader(w, r.Body, status.MaxConfigBytes))
	if err == nil {
		if deadlineSet {
			_ = controller.SetReadDeadline(time.Time{})
		}
		return source, nil
	}
	// An incomplete HTTP/1 body cannot be drained safely before replying.
	if r.ProtoMajor == 1 {
		w.Header().Set("Connection", "close")
	}
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return nil, domain.ErrTooLarge
	case errors.Is(err, os.ErrDeadlineExceeded):
		return nil, context.DeadlineExceeded
	default:
		if canceled := r.Context().Err(); canceled != nil {
			return nil, canceled
		}
		return nil, domain.ErrInvalid
	}
}

func interfaceName(r *http.Request) string {
	name := chi.URLParam(r, "name")
	if r.URL.RawPath != "" {
		name, _ = url.PathUnescape(name)
	}
	return name
}

func writeStatus(w http.ResponseWriter, link domain.Interface) {
	w.Header().Set("Content-Type", "application/json")
	result := response{
		Name: link.Name, MTU: link.MTU, Up: link.Up, AppliedSHA256: link.AppliedSHA256,
		KeepAliveExpiresAt: link.KeepAliveExpiresAt, Recreated: link.Recreated,
		NodeVersion: link.Versions.Node, KernelRelease: link.Versions.Kernel, ToolsVersion: link.Versions.Tools,
		InterfaceIndex: link.Index,
	}
	if current := link.Configuration; current != nil {
		result.Configuration = &configurationResponse{ListenPort: current.ListenPort, Addresses: current.Addresses}
		if current.PublicKey != [32]byte{} {
			result.Configuration.PublicKey = current.PublicKey[:]
		}
	}
	_ = json.NewEncoder(w).Encode(result)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, peersdomain.ErrInvalid):
		http.Error(w, peersdomain.ErrInvalid.Error(), http.StatusBadRequest)
	case errors.Is(err, peersdomain.ErrTooMany):
		http.Error(w, peersdomain.ErrTooMany.Error(), http.StatusRequestEntityTooLarge)
	case errors.Is(err, peersdomain.ErrUnconfirmed):
		http.Error(w, peersdomain.ErrUnconfirmed.Error(), http.StatusServiceUnavailable)
	case errors.Is(err, peersdomain.ErrPrefixConflict), errors.Is(err, peersdomain.ErrCapacity):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, domain.ErrConflict):
		http.Error(w, domain.ErrConflict.Error(), http.StatusConflict)
	case errors.Is(err, domain.ErrInvalid):
		http.Error(w, domain.ErrInvalid.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrTooLarge):
		http.Error(w, domain.ErrTooLarge.Error(), http.StatusRequestEntityTooLarge)
	case errors.Is(err, domain.ErrUnconfirmed):
		http.Error(w, domain.ErrUnconfirmed.Error(), http.StatusServiceUnavailable)
	case errors.Is(err, domain.ErrNotFound):
		http.Error(w, domain.ErrNotFound.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrBusy):
		http.Error(w, domain.ErrBusy.Error(), http.StatusTooManyRequests)
	case errors.Is(err, context.Canceled):
		http.Error(w, "wireguard request canceled", http.StatusRequestTimeout)
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "wireguard status deadline exceeded", http.StatusGatewayTimeout)
	default:
		http.Error(w, domain.ErrUnavailable.Error(), http.StatusServiceUnavailable)
	}
}
