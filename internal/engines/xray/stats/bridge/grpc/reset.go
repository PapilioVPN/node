package grpc

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *handlers) ResetTrafficCounter(ctx context.Context, req *statsv1.XrayTrafficResetRequest) (*statsv1.XrayTrafficResetResult, error) {
	var direction domain.Direction
	switch req.GetDirection() {
	case statsv1.XrayTrafficDirection_XRAY_TRAFFIC_DIRECTION_UPLINK:
		direction = domain.Uplink
	case statsv1.XrayTrafficDirection_XRAY_TRAFFIC_DIRECTION_DOWNLINK:
		direction = domain.Downlink
	}
	bytes, err := h.traffic.Reset(ctx, domain.Counter{
		ID: req.GetId(), Scope: trafficScope(req.GetScope()), Name: req.GetName(), Direction: direction,
	})
	if err != nil {
		return nil, resetError(err)
	}
	return &statsv1.XrayTrafficResetResult{PreviousBytes: bytes}, nil
}

func resetError(err error) error {
	effect := statsv1.XrayTrafficResetFailure_NOT_APPLIED
	if errors.Is(err, domain.ErrResetUnknown) {
		effect = statsv1.XrayTrafficResetFailure_UNKNOWN
	}
	result := resetStatus(err)
	withEffect, detailErr := result.WithDetails(&statsv1.XrayTrafficResetFailure{Effect: effect})
	if detailErr != nil {
		return result.Err()
	}
	return withEffect.Err()
}

func resetStatus(err error) *status.Status {
	switch {
	case errors.Is(err, domain.ErrResetUnknown):
		return status.New(codes.Unknown, domain.ErrResetUnknown.Error())
	case errors.Is(err, domain.ErrResetDisabled):
		return status.New(codes.PermissionDenied, domain.ErrResetDisabled.Error())
	case errors.Is(err, domain.ErrResetBusy):
		return status.New(codes.ResourceExhausted, domain.ErrResetBusy.Error())
	default:
		return status.Convert(trafficError(err))
	}
}

func (h *handlers) ResetTrafficPair(ctx context.Context, req *statsv1.XrayTrafficPairResetRequest) (*statsv1.XrayTrafficPairResetResult, error) {
	result, err := h.traffic.ResetPair(ctx, domain.CounterPair{
		ID: req.GetId(), Scope: trafficScope(req.GetScope()), Name: req.GetName(),
	})
	if err != nil && result.Uplink.Effect == "" {
		return nil, resetError(err)
	}
	reply := &statsv1.XrayTrafficPairResetResult{
		Uplink: new(statsv1.XrayTrafficDirectionReset), Downlink: new(statsv1.XrayTrafficDirectionReset),
	}
	setDirectionReset(reply.Uplink, &result.Uplink)
	setDirectionReset(reply.Downlink, &result.Downlink)
	if err == nil {
		return reply, nil
	}
	failure := status.New(codes.Aborted, "Xray traffic pair reset interrupted")
	if errors.Is(err, domain.ErrResetUnknown) {
		failure = resetStatus(err)
	}
	withProgress, detailErr := failure.WithDetails(reply)
	if detailErr != nil {
		return nil, failure.Err()
	}
	return nil, withProgress.Err()
}

func setDirectionReset(reply *statsv1.XrayTrafficDirectionReset, result *domain.DirectionReset) {
	switch result.Effect {
	case domain.ResetAcknowledged:
		reply.Effect = statsv1.XrayTrafficDirectionReset_ACKNOWLEDGED
		reply.PreviousBytes = &result.PreviousBytes
	case domain.ResetMissing:
		reply.Effect = statsv1.XrayTrafficDirectionReset_MISSING
	case domain.ResetNotApplied:
		reply.Effect = statsv1.XrayTrafficDirectionReset_NOT_APPLIED
	case domain.ResetUnknown:
		reply.Effect = statsv1.XrayTrafficDirectionReset_UNKNOWN
	case domain.ResetNotAttempted:
		reply.Effect = statsv1.XrayTrafficDirectionReset_NOT_ATTEMPTED
	}
}
