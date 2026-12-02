// Package grpc exposes WireGuard interface operations over gRPC.
package grpc

//go:generate protoc -I . --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/v1/interfaces.proto

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	interfacestatus "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/services"
	peersdomain "github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
	peers "github.com/PapilioVPN/node/internal/engines/wireguard/peers/services"
	traffic "github.com/PapilioVPN/node/internal/engines/wireguard/stats/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type handlers struct {
	interfacesv1.UnimplementedWireGuardInterfacesServiceServer
	service    *interfacestatus.Status
	peerStats  *traffic.Traffic
	managed    *interfacestatus.Service
	validator  *interfacestatus.Validator
	membership *peers.Membership
}

func Register(server grpc.ServiceRegistrar, service *interfacestatus.Status, peerStats *traffic.Traffic, managed *interfacestatus.Service, validator *interfacestatus.Validator, membership *peers.Membership) {
	interfacesv1.RegisterWireGuardInterfacesServiceServer(server, &handlers{
		service: service, peerStats: peerStats, managed: managed, validator: validator, membership: membership,
	})
}

func (h *handlers) ListPeers(ctx context.Context, req *interfacesv1.WireGuardInterfaceRequest) (*interfacesv1.WireGuardPeerMembership, error) {
	observed, err := h.membership.List(ctx, req.GetName())
	if err != nil {
		return nil, readError(err)
	}
	result := &interfacesv1.WireGuardPeerMembership{Peers: make([]*interfacesv1.WireGuardPeerMember, len(observed))}
	for i := range observed {
		peer := &observed[i]
		ips := make([]string, len(peer.AllowedIPs))
		for j, prefix := range peer.AllowedIPs {
			ips[j] = prefix.String()
		}
		result.Peers[i] = &interfacesv1.WireGuardPeerMember{PublicKey: peer.PublicKey[:], AllowedIps: ips}
	}
	return result, nil
}

func (h *handlers) GetStatus(ctx context.Context, req *interfacesv1.WireGuardInterfaceRequest) (*interfacesv1.WireGuardInterfaceStatus, error) {
	result, err := h.service.GetStatus(ctx, req.GetName(), req.GetIncludeConfiguration())
	if err != nil {
		return nil, readError(err)
	}
	return response(result), nil
}

func (h *handlers) Start(ctx context.Context, req *interfacesv1.WireGuardStartRequest) (*interfacesv1.WireGuardInterfaceStatus, error) {
	if h.managed == nil {
		return nil, status.Error(codes.Unimplemented, "wireguard management is disabled")
	}
	var seconds *uint32
	if req != nil {
		seconds = req.KeepAliveSeconds
	}
	result, err := h.managed.StartWithLease(ctx, req.GetName(), req.GetConfigJson(), seconds)
	if err != nil {
		return nil, readError(err)
	}
	result.Versions = h.service.Versions()
	return response(result), nil
}

func (h *handlers) Stop(ctx context.Context, req *interfacesv1.WireGuardInterfaceRequest) (*interfacesv1.WireGuardStopResponse, error) {
	if h.managed == nil {
		return nil, status.Error(codes.Unimplemented, "wireguard management is disabled")
	}
	if err := h.managed.Stop(ctx, req.GetName()); err != nil {
		return nil, readError(err)
	}
	return &interfacesv1.WireGuardStopResponse{}, nil
}

func (h *handlers) ValidateConfig(ctx context.Context, req *interfacesv1.WireGuardValidateConfigRequest) (*interfacesv1.WireGuardConfigValidation, error) {
	issue, err := h.validator.Check(ctx, req.GetName(), req.GetConfigJson())
	if err != nil {
		return nil, readError(err)
	}
	return &interfacesv1.WireGuardConfigValidation{
		Valid: issue == domain.ConfigIssueNone,
		Issue: interfacesv1.WireGuardConfigIssue(issue),
	}, nil
}

func (h *handlers) SyncPeers(ctx context.Context, req *interfacesv1.WireGuardSyncPeersRequest) (*interfacesv1.WireGuardPeerSyncResult, error) {
	if h.managed == nil {
		return nil, status.Error(codes.Unimplemented, "wireguard management is disabled")
	}
	desired := req.GetDesired()
	if desired == nil {
		return nil, readError(peersdomain.ErrInvalid)
	}
	if len(desired.GetPeers()) > peersdomain.MaxPeers {
		return nil, readError(peersdomain.ErrTooMany)
	}
	input := make([]peersdomain.Input, len(desired.GetPeers()))
	for i, peer := range desired.GetPeers() {
		input[i] = peerInput(peer)
	}
	return peerResult(h.managed.SyncPeers(ctx, req.GetName(), input, req.GetReconcile()))
}

func response(result domain.Interface) *interfacesv1.WireGuardInterfaceStatus {
	reply := &interfacesv1.WireGuardInterfaceStatus{Name: result.Name, Mtu: result.MTU, Up: result.Up}
	reply.NodeVersion, reply.KernelRelease, reply.WireguardToolsVersion = result.Versions.Node, result.Versions.Kernel, result.Versions.Tools
	reply.Recreated = result.Recreated
	reply.InterfaceIndex = uint32(result.Index)
	if !result.KeepAliveExpiresAt.IsZero() {
		reply.KeepAliveExpiresAt = timestamppb.New(result.KeepAliveExpiresAt)
	}
	if result.AppliedSHA256 != "" {
		reply.AppliedConfigSha256 = proto.String(result.AppliedSHA256)
	}
	if current := result.Configuration; current != nil {
		configuration := &interfacesv1.WireGuardInterfaceConfiguration{
			ListenPort: uint32(current.ListenPort),
			Addresses:  make([]string, len(current.Addresses)),
		}
		if current.PublicKey != [32]byte{} {
			configuration.PublicKey = current.PublicKey[:]
		}
		for i, prefix := range current.Addresses {
			configuration.Addresses[i] = prefix.String()
		}
		reply.Configuration = configuration
	}
	return reply
}

func readError(err error) error {
	switch {
	case errors.Is(err, peersdomain.ErrInvalid):
		return status.Error(codes.InvalidArgument, peersdomain.ErrInvalid.Error())
	case errors.Is(err, peersdomain.ErrTooMany):
		return status.Error(codes.ResourceExhausted, peersdomain.ErrTooMany.Error())
	case errors.Is(err, peersdomain.ErrUnconfirmed):
		return status.Error(codes.Unavailable, peersdomain.ErrUnconfirmed.Error())
	case errors.Is(err, peersdomain.ErrPrefixConflict), errors.Is(err, peersdomain.ErrCapacity):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrConflict):
		return status.Error(codes.FailedPrecondition, domain.ErrConflict.Error())
	case errors.Is(err, domain.ErrInvalid):
		return status.Error(codes.InvalidArgument, domain.ErrInvalid.Error())
	case errors.Is(err, domain.ErrTooLarge):
		return status.Error(codes.ResourceExhausted, domain.ErrTooLarge.Error())
	case errors.Is(err, domain.ErrUnconfirmed):
		return status.Error(codes.Unavailable, domain.ErrUnconfirmed.Error())
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrBusy):
		return status.Error(codes.ResourceExhausted, domain.ErrBusy.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "wireguard request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "wireguard status deadline exceeded")
	default:
		return status.Error(codes.Unavailable, domain.ErrUnavailable.Error())
	}
}
