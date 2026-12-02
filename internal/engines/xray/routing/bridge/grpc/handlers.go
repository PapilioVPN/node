// Package grpc exposes Xray routing reads over Node's gRPC API.
package grpc

import (
	"context"
	"errors"
	"net/netip"

	instancesdomain "github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/routing/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type handlers struct {
	routingv1.UnimplementedXrayRoutingServiceServer
	service *services.Service
}

func Register(server grpc.ServiceRegistrar, service *services.Service) {
	routingv1.RegisterXrayRoutingServiceServer(server, &handlers{service: service})
}

func (h *handlers) ListRoutingRules(ctx context.Context, req *routingv1.XrayRoutingRulesRequest) (*routingv1.XrayRoutingRules, error) {
	rules, err := h.service.ListRoutingRules(ctx, req.GetId())
	if err != nil {
		return nil, routingError(err)
	}

	items := make([]routingv1.XrayRoutingRule, len(rules))
	result := &routingv1.XrayRoutingRules{Rules: make([]*routingv1.XrayRoutingRule, len(rules))}
	for i, rule := range rules {
		items[i].RuleTag, items[i].OutboundTag = rule.RuleTag, rule.OutboundTag
		result.Rules[i] = &items[i]
	}
	return result, nil
}

func (h *handlers) GetBalancerInfo(ctx context.Context, req *routingv1.XrayBalancerInfoRequest) (*routingv1.XrayBalancerInfo, error) {
	info, err := h.service.GetBalancerInfo(ctx, req.GetId(), req.GetTag())
	if err != nil {
		return nil, routingError(err)
	}
	result := &routingv1.XrayBalancerInfo{OverrideTarget: info.OverrideTarget}
	if info.ReportedTargets != nil {
		result.ReportedTargets = &routingv1.XrayBalancerTargets{Tags: info.ReportedTargets}
	}
	return result, nil
}

func (h *handlers) TestRoute(ctx context.Context, req *routingv1.XrayTestRouteRequest) (*routingv1.XrayRouteSelection, error) {
	probe := domain.RouteProbe{
		InboundTag: req.GetInboundTag(), Network: req.GetNetwork(), TargetDomain: req.GetTargetDomain(),
		TargetPort: req.GetTargetPort(), Protocol: req.GetProtocol(), User: req.GetUser(), Attributes: req.GetAttributes(),
		SourcePort: req.GetSourcePort(), LocalPort: req.GetLocalPort(), VLESSRoute: req.GetVlessRoute(),
		PublishResult: req.GetPublishResult(),
	}
	if fields := req.GetFieldSelectors(); fields != nil {
		probe.FieldSelectors = fields.GetPrefixes()
		if probe.FieldSelectors == nil {
			probe.FieldSelectors = []string{}
		}
	}
	if rawIP := req.GetTargetIp(); rawIP != "" {
		var err error
		probe.TargetIP, err = netip.ParseAddr(rawIP)
		if err != nil {
			return nil, routingError(domain.ErrInvalid)
		}
	}
	var ok bool
	if probe.SourceIPs, ok = parseProbeIPs(req.GetSourceIps()); !ok {
		return nil, routingError(domain.ErrInvalid)
	}
	if probe.TargetIPs, ok = parseProbeIPs(req.GetTargetIps()); !ok {
		return nil, routingError(domain.ErrInvalid)
	}
	if probe.LocalIPs, ok = parseProbeIPs(req.GetLocalIps()); !ok {
		return nil, routingError(domain.ErrInvalid)
	}
	selection, err := h.service.TestRoute(ctx, req.GetId(), probe)
	if err != nil {
		return nil, routingError(err)
	}
	return &routingv1.XrayRouteSelection{
		OutboundTag: selection.OutboundTag, OutboundGroupTags: selection.OutboundGroupTags,
		InboundTag: selection.InboundTag, Network: selection.Network, TargetDomain: selection.TargetDomain,
		Protocol: selection.Protocol, User: selection.User, Attributes: selection.Attributes,
		SourceIps: probeIPStrings(selection.SourceIPs), TargetIps: probeIPStrings(selection.TargetIPs),
		LocalIps: probeIPStrings(selection.LocalIPs), SourcePort: selection.SourcePort,
		TargetPort: selection.TargetPort, LocalPort: selection.LocalPort,
	}, nil
}

func parseProbeIPs(raw []string) ([]netip.Addr, bool) {
	if len(raw) == 0 {
		return nil, true
	}
	if len(raw) > domain.MaxProbeIPs {
		return nil, false
	}
	ips := make([]netip.Addr, len(raw))
	for i, value := range raw {
		ip, err := netip.ParseAddr(value)
		if err != nil {
			return nil, false
		}
		ips[i] = ip
	}
	return ips, true
}

func probeIPStrings(ips []netip.Addr) []string {
	if len(ips) == 0 {
		return nil
	}
	names := make([]string, len(ips))
	for i, ip := range ips {
		names[i] = ip.String()
	}
	return names
}

func (h *handlers) OverrideBalancerTarget(ctx context.Context, req *routingv1.XrayOverrideBalancerTargetRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, routingError(domain.ErrInvalid)
	}
	if err := h.service.OverrideBalancerTarget(ctx, req.GetId(), req.GetTag(), req.Target); err != nil {
		return nil, routingError(err)
	}
	return &emptypb.Empty{}, nil
}

func (h *handlers) AddRoutingRule(ctx context.Context, req *routingv1.XrayAddRoutingRuleRequest) (*emptypb.Empty, error) {
	var mode domain.RuleMode
	switch req.GetMode() {
	case routingv1.XrayRoutingRuleMode_XRAY_ROUTING_RULE_MODE_UNSPECIFIED, routingv1.XrayRoutingRuleMode_XRAY_ROUTING_RULE_MODE_APPEND:
		mode = domain.AppendRule
	case routingv1.XrayRoutingRuleMode_XRAY_ROUTING_RULE_MODE_REPLACE:
		mode = domain.ReplaceRules
	default:
		return nil, routingError(domain.ErrInvalid)
	}
	change := domain.RuleChange{Source: req.GetRuleJson(), Mode: mode, ConfirmReplace: req.GetConfirmReplace()}
	if err := h.service.AddRoutingRule(ctx, req.GetId(), change); err != nil {
		return nil, routingError(err)
	}
	return &emptypb.Empty{}, nil
}

func (h *handlers) RemoveRoutingRule(ctx context.Context, req *routingv1.XrayRemoveRoutingRuleRequest) (*emptypb.Empty, error) {
	if err := h.service.RemoveRoutingRule(ctx, req.GetId(), req.GetRuleTag()); err != nil {
		return nil, routingError(err)
	}
	return &emptypb.Empty{}, nil
}

func routingError(err error) error {
	switch {
	case errors.Is(err, instancesdomain.ErrNotFound):
		return status.Error(codes.NotFound, instancesdomain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrBalancerNotFound):
		return status.Error(codes.NotFound, domain.ErrBalancerNotFound.Error())
	case errors.Is(err, domain.ErrRuleExists):
		return status.Error(codes.AlreadyExists, domain.ErrRuleExists.Error())
	case errors.Is(err, domain.ErrNoRoute):
		return status.Error(codes.NotFound, domain.ErrNoRoute.Error())
	case errors.Is(err, domain.ErrMutationUnknown):
		return status.Error(codes.Aborted, domain.ErrMutationUnknown.Error())
	case errors.Is(err, domain.ErrMutationFenced):
		return status.Error(codes.FailedPrecondition, domain.ErrMutationFenced.Error())
	case errors.Is(err, domain.ErrMutationBusy):
		return status.Error(codes.ResourceExhausted, domain.ErrMutationBusy.Error())
	case errors.Is(err, domain.ErrUnsupported):
		return status.Error(codes.Unimplemented, domain.ErrUnsupported.Error())
	case errors.Is(err, domain.ErrInvalid):
		return status.Error(codes.InvalidArgument, domain.ErrInvalid.Error())
	case errors.Is(err, domain.ErrBusy):
		return status.Error(codes.ResourceExhausted, domain.ErrBusy.Error())
	case errors.Is(err, domain.ErrTooLarge):
		return status.Error(codes.ResourceExhausted, domain.ErrTooLarge.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return status.Error(codes.Unavailable, domain.ErrUnavailable.Error())
	}
}
