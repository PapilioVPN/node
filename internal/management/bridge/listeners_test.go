package bridge

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"google.golang.org/grpc"
)

func TestBindFailureReleasesFirstListener(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := probe.Addr().String()
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	listeners := NewListeners(&http.Server{Addr: address}, grpc.NewServer(), occupied.Addr().String(), NewReadiness(), logger, func() {
		t.Error("startup bind failure reported as a serving failure")
	})
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := listeners.Start(ctx); err == nil {
		t.Fatal("management started with an occupied gRPC address")
	}
	reopened, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("HTTP listener survived failed startup: %v", err)
	}
	reopened.Close()
}
