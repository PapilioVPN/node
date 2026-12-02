package grpc

import (
	"context"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Handler(get func(context.Context) (domain.Stats, error), permit func(context.Context) bool) func(context.Context, *v1.Empty) (*v1.BackendStatsResponse, error) {
	return func(ctx context.Context, _ *v1.Empty) (*v1.BackendStatsResponse, error) {
		if !permit(ctx) {
			return nil, status.Error(codes.PermissionDenied, "operation not permitted")
		}
		s, err := get(ctx)
		if err != nil {
			code, message := bridge.Status(err)
			return nil, status.Error(code, message)
		}
		return bridge.Response(s), nil
	}
}
