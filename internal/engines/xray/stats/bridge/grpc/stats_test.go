package grpc

import (
	"context"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestBackendStats(t *testing.T) {
	for _, tt := range []struct {
		name   string
		permit bool
		err    error
		code   codes.Code
		calls  int
	}{
		{name: "unauthorized", code: codes.PermissionDenied},
		{name: "missing", permit: true, err: domain.ErrNoBackend, code: codes.Unavailable, calls: 1},
		{name: "stopped", permit: true, err: domain.ErrStopped, code: codes.Unavailable, calls: 1},
		{name: "deadline", permit: true, err: context.DeadlineExceeded, code: codes.DeadlineExceeded, calls: 1},
		{name: "failure", permit: true, err: status.Error(codes.Internal, "private"), code: codes.Internal, calls: 1},
		{name: "ready", permit: true, code: codes.OK, calls: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			handler := Handler(func(context.Context) (domain.Stats, error) {
				calls++
				return domain.Stats{Alloc: 1 << 50, Uptime: 42}, tt.err
			}, func(context.Context) bool { return tt.permit })
			got, err := handler(t.Context(), &v1.Empty{})
			if calls != tt.calls || status.Code(err) != tt.code || status.Convert(err).Message() == "private" {
				t.Fatalf("status = %v, calls = %d, want %v and %d without upstream diagnostics", err, calls, tt.code, tt.calls)
			}
			if tt.code == codes.OK && (got.GetAlloc() != 1<<50 || got.GetUptime() != 42) {
				t.Fatalf("response = %v", got)
			}
		})
	}
}
