package native

import (
	"context"
	"errors"
	"net/netip"

	"github.com/PapilioVPN/node/internal/engines/xray/routing/domain"
	"google.golang.org/grpc"
)

const testRouteMethod = "/xray.app.router.command.RoutingService/TestRoute"

var (
	probeOptions = []grpc.CallOption{grpc.StaticMethod(), grpc.MaxCallRecvMsgSize(64 << 10), grpc.MaxRetryRPCBufferSize(0)}
	probeFields  = []string{"outbound"}
)

func (c *Client) TestRoute(ctx context.Context, id string, probe domain.RouteProbe) (domain.RouteSelection, error) {
	var network int32
	switch probe.Network {
	case "tcp":
		network = 2
	case "udp":
		network = 3
	case "unix":
		network = 4
	}
	var native struct {
		context RouteContext
		request TestRouteRequest
	}
	native.context = RouteContext{
		InboundTag: probe.InboundTag, Network: network, TargetPort: probe.TargetPort,
		TargetDomain: probe.TargetDomain, Protocol: probe.Protocol, User: probe.User,
		Attributes: probe.Attributes, SourceIps: wireIPs(probe.SourceIPs), TargetIps: wireIPs(probe.TargetIPs),
		LocalIps: wireIPs(probe.LocalIPs), SourcePort: probe.SourcePort, LocalPort: probe.LocalPort, VlessRoute: probe.VLESSRoute,
	}
	if probe.TargetIP.IsValid() {
		native.context.TargetIps = [][]byte{probe.TargetIP.Unmap().AsSlice()}
	}
	native.request.RoutingContext = &native.context
	native.request.FieldSelectors = probe.FieldSelectors
	if native.request.FieldSelectors == nil {
		native.request.FieldSelectors = probeFields
	}
	native.request.PublishResult = probe.PublishResult
	var result RouteContext
	if err := c.invoke(ctx, id, testRouteMethod, &native.request, &result, probeOptions); err != nil {
		if exactNativeError(err, "common: not enough information for making a decision") {
			return domain.RouteSelection{}, errors.Join(domain.ErrNoRoute, err)
		}
		return domain.RouteSelection{}, err
	}
	return routeSelection(&result)
}

func routeSelection(result *RouteContext) (domain.RouteSelection, error) {
	s := domain.RouteSelection{
		OutboundTag: result.OutboundTag, OutboundGroupTags: result.OutboundGroupTags,
		InboundTag: result.InboundTag, TargetDomain: result.TargetDomain,
		Protocol: result.Protocol, User: result.User, Attributes: result.Attributes,
		SourcePort: result.SourcePort, TargetPort: result.TargetPort, LocalPort: result.LocalPort,
	}
	switch result.Network {
	case 0:
	case 2:
		s.Network = "tcp"
	case 3:
		s.Network = "udp"
	case 4:
		s.Network = "unix"
	default:
		return domain.RouteSelection{}, domain.ErrUnavailable
	}
	if s.SourcePort > 65535 || s.TargetPort > 65535 || s.LocalPort > 65535 {
		return domain.RouteSelection{}, domain.ErrUnavailable
	}
	var ok bool
	if s.SourceIPs, ok = parseWireIPs(result.SourceIps); !ok {
		return domain.RouteSelection{}, domain.ErrUnavailable
	}
	if s.TargetIPs, ok = parseWireIPs(result.TargetIps); !ok {
		return domain.RouteSelection{}, domain.ErrUnavailable
	}
	if s.LocalIPs, ok = parseWireIPs(result.LocalIps); !ok {
		return domain.RouteSelection{}, domain.ErrUnavailable
	}
	return s, nil
}

func wireIPs(ips []netip.Addr) [][]byte {
	if len(ips) == 0 {
		return nil
	}
	out := make([][]byte, len(ips))
	for i, ip := range ips {
		out[i] = ip.AsSlice()
	}
	return out
}

func parseWireIPs(ips [][]byte) ([]netip.Addr, bool) {
	if len(ips) == 0 {
		return nil, true
	}
	out := make([]netip.Addr, len(ips))
	for i, ip := range ips {
		a, ok := netip.AddrFromSlice(ip)
		if !ok {
			return nil, false
		}
		out[i] = a
	}
	return out, true
}
