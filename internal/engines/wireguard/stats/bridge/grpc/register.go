// Package grpc exposes WireGuard statistics over gRPC.
package grpc

//go:generate protoc -I . --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/v1/wireguard_stats.proto

import (
	"context"
	"errors"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/domain"
	traffic "github.com/PapilioVPN/node/internal/engines/wireguard/stats/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type handlers struct {
	statsv1.UnimplementedWireGuardStatsServiceServer
	service *traffic.Traffic
	usage   *traffic.Accounting
}

func Register(server grpc.ServiceRegistrar, service *traffic.Traffic, usage *traffic.Accounting) {
	statsv1.RegisterWireGuardStatsServiceServer(server, &handlers{service: service, usage: usage})
}

func (h *handlers) GetInterfaceTraffic(ctx context.Context, req *statsv1.WireGuardInterfaceTrafficRequest) (*statsv1.WireGuardInterfaceTraffic, error) {
	counters, err := h.service.GetInterfaceTraffic(ctx, req.GetName())
	if err != nil {
		return nil, trafficError(err)
	}
	return &statsv1.WireGuardInterfaceTraffic{RxBytes: counters.RXBytes, TxBytes: counters.TXBytes}, nil
}

func (h *handlers) GetPeerTraffic(ctx context.Context, req *statsv1.WireGuardPeerTrafficRequest) (*statsv1.WireGuardPeerTraffic, error) {
	return peerResponse(h.service.GetPeerTraffic(ctx, req.GetName(), req.GetPublicKey()))
}

func (h *handlers) ResetPeerTraffic(ctx context.Context, req *statsv1.WireGuardPeerTrafficRequest) (*statsv1.WireGuardPeerTraffic, error) {
	return peerResponse(h.service.ResetPeerTraffic(ctx, req.GetName(), req.GetPublicKey()))
}

func (h *handlers) GetInterfaceUsage(ctx context.Context, req *statsv1.WireGuardInterfaceTrafficRequest) (*statsv1.WireGuardInterfaceUsage, error) {
	return usageResponse(h.service.GetInterfaceUsage(ctx, req.GetName()))
}

func (h *handlers) ResetInterfaceUsage(ctx context.Context, req *statsv1.WireGuardInterfaceTrafficRequest) (*statsv1.WireGuardInterfaceUsage, error) {
	return usageResponse(h.service.ResetInterfaceUsage(ctx, req.GetName()))
}

func usageResponse(counters domain.Counters, err error) (*statsv1.WireGuardInterfaceUsage, error) {
	if err != nil {
		return nil, trafficError(err)
	}
	return &statsv1.WireGuardInterfaceUsage{RxBytes: counters.RXBytes, TxBytes: counters.TXBytes}, nil
}

func peerResponse(counters domain.Counters, err error) (*statsv1.WireGuardPeerTraffic, error) {
	if err != nil {
		return nil, trafficError(err)
	}
	return &statsv1.WireGuardPeerTraffic{RxBytes: counters.RXBytes, TxBytes: counters.TXBytes}, nil
}

func trafficError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidPeerKey):
		return status.Error(codes.InvalidArgument, domain.ErrInvalidPeerKey.Error())
	case errors.Is(err, domain.ErrPeerNotFound), errors.Is(err, interfacesdomain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, interfacesdomain.ErrBusy), errors.Is(err, domain.ErrResetCapacity):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, domain.ErrResetDisabled), errors.Is(err, domain.ErrLinkResetDisabled):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "wireguard request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "wireguard traffic deadline exceeded")
	default:
		return status.Error(codes.Unavailable, "wireguard traffic is unavailable")
	}
}
