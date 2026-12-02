// Package http exposes Xray routing reads over Node's HTTP API.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"

	instancesdomain "github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/services"
	"github.com/go-chi/chi/v5"
)

type balancerTargets struct {
	Tags []string `json:"tags"`
}

type balancerInfo struct {
	OverrideTarget  *string          `json:"override_target,omitempty"`
	ReportedTargets *balancerTargets `json:"reported_targets,omitempty"`
}

func Register(router chi.Router, service *services.Service) {
	const base = "/v1/xray/instances/{id}/routing"
	router.Post(base+"/tests", testRoute(service))
	router.Post(base+"/rules", addRule(service))
	router.Delete(base+"/rules", removeRule(service))
	router.Put(base+"/balancer/override", overrideBalancer(service))
	router.Get(base+"/rules", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		rules, err := service.ListRoutingRules(r.Context(), chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		writeRules(w, rules)
	})
	router.Get(base+"/balancer", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(values["tag"]) != 1 {
			writeError(w, domain.ErrInvalid)
			return
		}
		info, err := service.GetBalancerInfo(r.Context(), chi.URLParam(r, "id"), values.Get("tag"))
		if err != nil {
			writeError(w, err)
			return
		}
		result := balancerInfo{OverrideTarget: info.OverrideTarget}
		if info.ReportedTargets != nil {
			result.ReportedTargets = &balancerTargets{Tags: info.ReportedTargets}
		}
		writeJSON(w, result)
	})
}

type routeProbe struct {
	InboundTag     string            `json:"inbound_tag"`
	Network        string            `json:"network"`
	TargetIP       netip.Addr        `json:"target_ip"`
	TargetPort     uint32            `json:"target_port"`
	TargetDomain   string            `json:"target_domain"`
	Protocol       string            `json:"protocol"`
	User           string            `json:"user"`
	Attributes     map[string]string `json:"attributes"`
	FieldSelectors []string          `json:"field_selectors"`
	PublishResult  bool              `json:"publish_result"`
	SourceIPs      []netip.Addr      `json:"source_ips"`
	TargetIPs      []netip.Addr      `json:"target_ips"`
	LocalIPs       []netip.Addr      `json:"local_ips"`
	SourcePort     uint32            `json:"source_port"`
	LocalPort      uint32            `json:"local_port"`
	VLESSRoute     uint32            `json:"vless_route"`
}

type routeSelection struct {
	OutboundTag       string            `json:"outbound_tag"`
	OutboundGroupTags []string          `json:"outbound_group_tags,omitempty"`
	InboundTag        string            `json:"inbound_tag,omitempty"`
	Network           string            `json:"network,omitempty"`
	TargetDomain      string            `json:"target_domain,omitempty"`
	Protocol          string            `json:"protocol,omitempty"`
	User              string            `json:"user,omitempty"`
	Attributes        map[string]string `json:"attributes,omitempty"`
	SourceIPs         []netip.Addr      `json:"source_ips,omitempty"`
	TargetIPs         []netip.Addr      `json:"target_ips,omitempty"`
	LocalIPs          []netip.Addr      `json:"local_ips,omitempty"`
	SourcePort        uint32            `json:"source_port,omitempty"`
	TargetPort        uint32            `json:"target_port,omitempty"`
	LocalPort         uint32            `json:"local_port,omitempty"`
}

func testRoute(service *services.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var probe *routeProbe
		if !decodeJSON(w, r, &probe) || probe == nil {
			writeError(w, domain.ErrInvalid)
			return
		}
		selection, err := service.TestRoute(r.Context(), chi.URLParam(r, "id"), domain.RouteProbe(*probe))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, routeSelection(selection))
	}
}

func overrideBalancer(service *services.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		values, err := url.ParseQuery(r.URL.RawQuery)
		var body struct {
			Target *string `json:"target"`
		}
		if err != nil || len(values["tag"]) != 1 || !decodeJSON(w, r, &body) {
			writeError(w, domain.ErrInvalid)
			return
		}
		if err := service.OverrideBalancerTarget(r.Context(), chi.URLParam(r, "id"), values.Get("tag"), body.Target); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return false
	}
	_, err := decoder.Token()
	return err == io.EOF
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, instancesdomain.ErrNotFound):
		http.Error(w, instancesdomain.ErrNotFound.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrBalancerNotFound):
		http.Error(w, domain.ErrBalancerNotFound.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrRuleExists):
		http.Error(w, domain.ErrRuleExists.Error(), http.StatusConflict)
	case errors.Is(err, domain.ErrNoRoute):
		http.Error(w, domain.ErrNoRoute.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrMutationUnknown):
		http.Error(w, domain.ErrMutationUnknown.Error(), http.StatusBadGateway)
	case errors.Is(err, domain.ErrMutationFenced):
		http.Error(w, domain.ErrMutationFenced.Error(), http.StatusConflict)
	case errors.Is(err, domain.ErrMutationBusy):
		http.Error(w, domain.ErrMutationBusy.Error(), http.StatusTooManyRequests)
	case errors.Is(err, domain.ErrUnsupported):
		http.Error(w, domain.ErrUnsupported.Error(), http.StatusNotImplemented)
	case errors.Is(err, domain.ErrInvalid):
		http.Error(w, domain.ErrInvalid.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrBusy):
		http.Error(w, domain.ErrBusy.Error(), http.StatusTooManyRequests)
	case errors.Is(err, domain.ErrTooLarge):
		http.Error(w, domain.ErrTooLarge.Error(), http.StatusUnprocessableEntity)
	case errors.Is(err, context.Canceled):
		http.Error(w, "Xray routing request canceled", http.StatusRequestTimeout)
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "Xray routing request deadline exceeded", http.StatusGatewayTimeout)
	default:
		http.Error(w, domain.ErrUnavailable.Error(), http.StatusServiceUnavailable)
	}
}
