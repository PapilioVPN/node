package http

import (
	"context"
	"io"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"
)

func TestBackendStats(t *testing.T) {
	for _, tt := range []struct {
		name, method string
		permit       bool
		err          error
		code, calls  int
	}{
		{name: "unauthorized", method: stdhttp.MethodGet, code: 403},
		{name: "missing", method: stdhttp.MethodGet, permit: true, err: domain.ErrNoBackend, code: 500, calls: 1},
		{name: "stopped", method: stdhttp.MethodGet, permit: true, err: domain.ErrStopped, code: 503, calls: 1},
		{name: "timeout", method: stdhttp.MethodGet, permit: true, err: context.DeadlineExceeded, code: 504, calls: 1},
		{name: "ready", method: stdhttp.MethodGet, permit: true, code: 200, calls: 1},
		{name: "wrong method", method: stdhttp.MethodPost, permit: true, code: 405},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			calls := 0
			Register(app, t.Context(), func(context.Context) (domain.Stats, error) {
				calls++
				return domain.Stats{NumGoroutine: 6, NumGC: 9, Alloc: 1 << 50, TotalAlloc: 1 << 51, Sys: 1 << 52, Mallocs: 100, Frees: 22, LiveObjects: 78, PauseTotalNs: 99, Uptime: 42}, tt.err
			}, func(fiber.Ctx) bool { return tt.permit })
			response, err := app.Test(httptest.NewRequest(tt.method, "/stats/backend", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.code || calls != tt.calls {
				t.Fatalf("status = %d, calls = %d, want %d and %d", response.StatusCode, calls, tt.code, tt.calls)
			}
			if tt.code != 200 {
				return
			}
			data, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			got := &v1.BackendStatsResponse{}
			if err := proto.Unmarshal(data, got); err != nil {
				t.Fatal(err)
			}
			want := &v1.BackendStatsResponse{NumGoroutine: 6, NumGc: 9, Alloc: 1 << 50, TotalAlloc: 1 << 51, Sys: 1 << 52, Mallocs: 100, Frees: 22, LiveObjects: 78, PauseTotalNs: 99, Uptime: 42}
			if response.Header.Get("Content-Type") != "application/x-protobuf" || !proto.Equal(got, want) {
				t.Fatalf("unexpected wire response: %v", got)
			}
		})
	}
}
