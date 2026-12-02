package grpc

//go:generate protoc -I . --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/v1/runtime_stats.proto proto/v1/traffic.proto proto/v1/online.proto

import (
	"context"
	"errors"

	instancesdomain "github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func response(result domain.Snapshot, err error) (*statsv1.XrayRuntimeStats, error) {
	if err != nil {
		switch {
		case errors.Is(err, instancesdomain.ErrNotFound):
			return nil, status.Error(codes.NotFound, instancesdomain.ErrNotFound.Error())
		case errors.Is(err, domain.ErrBusy):
			return nil, status.Error(codes.ResourceExhausted, domain.ErrBusy.Error())
		case errors.Is(err, context.Canceled):
			return nil, status.Error(codes.Canceled, "xray statistics request canceled")
		case errors.Is(err, context.DeadlineExceeded):
			return nil, status.Error(codes.DeadlineExceeded, "xray statistics request deadline exceeded")
		default:
			return nil, status.Error(codes.Unavailable, domain.ErrUnavailable.Error())
		}
	}
	return &statsv1.XrayRuntimeStats{
		Goroutines: result.Goroutines, GcCount: result.GCCount,
		HeapAllocatedBytes: result.HeapAllocatedBytes, TotalAllocatedBytes: result.TotalAllocatedBytes,
		SystemBytes: result.SystemBytes, Mallocs: result.Mallocs, Frees: result.Frees,
		LiveObjects: result.LiveObjects, GcPauseTotalNanoseconds: result.GCPauseTotalNanoseconds,
		UptimeSeconds: result.UptimeSeconds,
	}, nil
}
