package bridge

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Response(s domain.Stats) *v1.BackendStatsResponse {
	return &v1.BackendStatsResponse{
		NumGoroutine: s.NumGoroutine, NumGc: s.NumGC,
		Alloc: s.Alloc, TotalAlloc: s.TotalAlloc, Sys: s.Sys,
		Mallocs: s.Mallocs, Frees: s.Frees, LiveObjects: s.LiveObjects,
		PauseTotalNs: s.PauseTotalNs, Uptime: s.Uptime,
	}
}

// Status discards upstream diagnostics while preserving operation failure codes.
func Status(err error) (codes.Code, string) {
	return statusFor(err, "read backend stats")
}

func statusFor(err error, failure string) (codes.Code, string) {
	switch {
	case errors.Is(err, domain.ErrNoBackend):
		return codes.Unavailable, domain.ErrNoBackend.Error()
	case errors.Is(err, domain.ErrStopped):
		return codes.Unavailable, domain.ErrStopped.Error()
	case errors.Is(err, context.Canceled):
		return codes.Canceled, "read backend stats canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return codes.DeadlineExceeded, "read backend stats timed out"
	default:
		code := status.Code(err)
		if code == codes.OK {
			code = codes.Internal
		}
		return code, failure
	}
}
