package main

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/server"
)

func TestRunRequiresListener(t *testing.T) {
	err := serveNode(t.Context(), Config{})
	if err == nil || !strings.Contains(err.Error(), "http.listen or grpc.listen") {
		t.Errorf("Run error = %v, want missing listener error", err)
	}
}

func TestRunLoadsTLSBeforeBinding(t *testing.T) {
	occupied, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	err = serveNode(t.Context(), Config{
		HTTP: HTTP{Listen: occupied.Addr().(*net.TCPAddr).AddrPort()},
		TLS:  &server.TLS{CertFile: filepath.Join(t.TempDir(), "missing.pem")},
	})
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "tls.cert_file") {
		t.Errorf("Run error = %v, want certificate failure before bind failure", err)
	}
}

func TestRunReleasesSiblingOnBindFailure(t *testing.T) {
	local := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}
	occupied, err := net.ListenTCP("tcp", local)
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	reserved, err := net.ListenTCP("tcp", local)
	if err != nil {
		t.Fatal(err)
	}
	address := reserved.Addr().(*net.TCPAddr)
	if err := reserved.Close(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	err = serveNode(ctx, Config{
		Node: Node{ShutdownTimeout: time.Second},
		HTTP: HTTP{Listen: address.AddrPort()},
		GRPC: GRPC{Listen: occupied.Addr().(*net.TCPAddr).AddrPort()},
	})
	if !errors.Is(err, syscall.EADDRINUSE) || !strings.Contains(err.Error(), "listen gRPC") {
		t.Fatalf("Run error = %v, want gRPC bind failure", err)
	}
	rebound, err := net.ListenTCP("tcp", address)
	if err != nil {
		t.Fatalf("HTTP listener was not released: %v", err)
	}
	rebound.Close()
}
