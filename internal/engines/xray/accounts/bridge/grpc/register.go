package grpc

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/accounts/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
	membership "github.com/PapilioVPN/node/internal/engines/xray/accounts/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type handlers struct {
	accountsv1.UnimplementedXrayAccountsServiceServer
	service *membership.Service
}

func Register(server grpc.ServiceRegistrar, service *membership.Service) {
	accountsv1.RegisterXrayAccountsServiceServer(server, &handlers{service: service})
}

func (h *handlers) AddVLESSAccount(ctx context.Context, req *accountsv1.AddVLESSAccountRequest) (*emptypb.Empty, error) {
	err := h.service.Add(ctx, domain.AddRequest{
		Scope: domain.Scope{InstanceID: req.GetId(), InboundTag: req.GetInboundTag()},
		Email: req.GetEmail(),
		UUID:  req.GetUuid(),
	})
	if err != nil {
		return nil, accountError(err)
	}
	return &emptypb.Empty{}, nil
}

func (h *handlers) RemoveVLESSAccount(ctx context.Context, req *accountsv1.RemoveVLESSAccountRequest) (*emptypb.Empty, error) {
	err := h.service.Remove(ctx, domain.RemoveRequest{
		Scope: domain.Scope{InstanceID: req.GetId(), InboundTag: req.GetInboundTag()},
		Email: req.GetEmail(),
	})
	if err != nil {
		return nil, accountError(err)
	}
	return &emptypb.Empty{}, nil
}

func (h *handlers) CountVLESSAccounts(ctx context.Context, req *accountsv1.CountVLESSAccountsRequest) (*accountsv1.CountVLESSAccountsResponse, error) {
	count, err := h.service.Count(ctx, domain.Scope{InstanceID: req.GetId(), InboundTag: req.GetInboundTag()})
	if err != nil {
		return nil, accountError(err)
	}
	return &accountsv1.CountVLESSAccountsResponse{Count: count}, nil
}

func accountError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		return status.Error(codes.InvalidArgument, domain.ErrInvalid.Error())
	case errors.Is(err, domain.ErrInstanceMissing), errors.Is(err, domain.ErrInboundMissing), errors.Is(err, domain.ErrAccountMissing):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrProtocol), errors.Is(err, domain.ErrAmbiguous), errors.Is(err, domain.ErrFenced):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrExists):
		return status.Error(codes.AlreadyExists, domain.ErrExists.Error())
	case errors.Is(err, domain.ErrUnknownEffect):
		return status.Error(codes.Aborted, domain.ErrUnknownEffect.Error())
	case errors.Is(err, domain.ErrBusy), errors.Is(err, domain.ErrTooLarge):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return status.Error(codes.Unavailable, domain.ErrUnavailable.Error())
	}
}
