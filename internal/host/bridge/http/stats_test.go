package http

import (
	"context"
	"errors"
	"io"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	v1 "github.com/PapilioVPN/node/internal/host/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/host/domain"
	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"
)

func TestSystemStatsHTTP(t *testing.T) {
	sample := domain.Stats{
		MemTotal: 1024, MemUsed: 512, CPUCores: 4, CPUUsage: 12.5,
		Incoming: 123, Outgoing: 456, Uptime: 42,
	}
	for _, tt := range []struct {
		name, method string
		permit       bool
		err          error
		code, calls  int
		text         string
	}{
		{name: "unauthorized", method: stdhttp.MethodGet, code: 403},
		{name: "missing", method: stdhttp.MethodGet, permit: true, err: domain.ErrNoBackend, code: 500, calls: 1, text: "backend not initialized\n"},
		{name: "stopped", method: stdhttp.MethodGet, permit: true, err: domain.ErrBackendStopped, code: 503, calls: 1, text: "core is not started yet\n"},
		{name: "internal", method: stdhttp.MethodGet, permit: true, err: errors.New("private upstream error"), code: 500, calls: 1, text: "read system stats\n"},
		{name: "ready", method: stdhttp.MethodGet, permit: true, code: 200, calls: 1},
		{name: "wrong method", method: stdhttp.MethodPost, permit: true, code: 405},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			calls := 0
			Register(app, t.Context(), func(context.Context) (domain.Stats, error) {
				calls++
				return sample, tt.err
			}, func(fiber.Ctx) bool { return tt.permit })
			response, err := app.Test(httptest.NewRequest(tt.method, "/stats/system", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.code || calls != tt.calls {
				t.Fatalf("status = %d, calls = %d, want %d and %d", response.StatusCode, calls, tt.code, tt.calls)
			}
			data, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if tt.text != "" && string(data) != tt.text {
				t.Fatalf("body = %q, want %q", data, tt.text)
			}
			if tt.code == 200 {
				if response.Header.Get("Content-Type") != "application/x-protobuf" {
					t.Fatalf("content type = %s", response.Header.Get("Content-Type"))
				}
				var got v1.SystemStatsResponse
				if err := proto.Unmarshal(data, &got); err != nil {
					t.Fatal(err)
				}
				if got.GetMemTotal() != sample.MemTotal || got.GetMemUsed() != sample.MemUsed ||
					got.GetCpuCores() != sample.CPUCores || got.GetCpuUsage() != sample.CPUUsage ||
					got.GetIncomingBandwidthSpeed() != sample.Incoming ||
					got.GetOutgoingBandwidthSpeed() != sample.Outgoing || got.GetUptime() != sample.Uptime {
					t.Errorf("unexpected wire response: %v", &got)
				}
			}
		})
	}
}
