package grpc

import (
	"context"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Traffic(get func(context.Context, domain.TrafficRequest) ([]domain.Counter, error), permit func(context.Context, bool) bool) func(context.Context, *v1.StatRequest) (*v1.StatResponse, error) {
	return func(ctx context.Context, in *v1.StatRequest) (*v1.StatResponse, error) {
		if !permit(ctx, in.GetReset_()) {
			return nil, status.Error(codes.PermissionDenied, "operation not permitted")
		}
		req, err := bridge.TrafficRequest(in)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		counters, err := get(ctx, req)
		if err != nil {
			code, message := bridge.TrafficStatus(err)
			return nil, status.Error(code, message)
		}
		return bridge.TrafficResponse(counters), nil
	}
}
