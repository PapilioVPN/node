// Package grpcapi maps private Hysteria error causes to the public RPC contract.
package grpcapi

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/hysteria/internal/fault"
	logsdomain "github.com/PapilioVPN/node/internal/engines/hysteria/logs/domain"
	"github.com/PapilioVPN/node/internal/engines/hysteria/stats/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ErrorStatus(err error) *status.Status {
	switch {
	case errors.Is(err, fault.ErrNotFound), errors.Is(err, domain.ErrNotFound):
		return status.New(codes.NotFound, fault.ErrNotFound.Error())
	case errors.Is(err, fault.ErrInvalid), errors.Is(err, domain.ErrInvalid):
		return status.New(codes.InvalidArgument, fault.ErrInvalid.Error())
	case errors.Is(err, fault.ErrTooLarge):
		return status.New(codes.ResourceExhausted, fault.ErrTooLarge.Error())
	case errors.Is(err, fault.ErrBusy):
		return status.New(codes.Aborted, fault.ErrBusy.Error())
	case errors.Is(err, fault.ErrInactive), errors.Is(err, domain.ErrInactive), errors.Is(err, logsdomain.ErrInactive):
		return status.New(codes.FailedPrecondition, fault.ErrInactive.Error())
	case errors.Is(err, domain.ErrCapacity), errors.Is(err, logsdomain.ErrCapacity):
		return status.New(codes.ResourceExhausted, "Hysteria operation capacity reached")
	case errors.Is(err, domain.ErrTooLarge):
		return status.New(codes.ResourceExhausted, domain.ErrTooLarge.Error())
	case errors.Is(err, domain.ErrEffectUnknown):
		return status.New(codes.Unavailable, domain.ErrEffectUnknown.Error())
	case errors.Is(err, context.Canceled):
		return status.New(codes.Canceled, "Hysteria operation canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.New(codes.DeadlineExceeded, "Hysteria operation deadline exceeded")
	default:
		return status.New(codes.Unavailable, fault.ErrUnavailable.Error())
	}
}
