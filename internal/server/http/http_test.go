package http

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	stdhttp "net/http"
	"syscall"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/server"
)

func TestServeLiveness(t *testing.T) {
	listener := localListener(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	var serveErr error
	go func() {
		defer close(done)
		serveErr = serve(ctx, listener, newApp(nil), time.Second, nil)
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(4 * time.Second):
			t.Error("HTTP server did not stop")
		}
	}()

	transport := &stdhttp.Transport{}
	defer transport.CloseIdleConnections()
	client := &stdhttp.Client{Timeout: time.Second, Transport: transport}
	base := "http://" + listener.Addr().String()
	for _, tt := range []struct {
		method string
		path   string
		status int
	}{
		{stdhttp.MethodGet, "/livez", stdhttp.StatusOK},
		{stdhttp.MethodHead, "/livez", stdhttp.StatusOK},
		{stdhttp.MethodPost, "/livez", stdhttp.StatusMethodNotAllowed},
		{stdhttp.MethodGet, "/readyz", stdhttp.StatusNotFound},
	} {
		t.Run(tt.method+tt.path, func(t *testing.T) {
			request, err := stdhttp.NewRequestWithContext(t.Context(), tt.method, base+tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			response, err := client.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if tt.method == stdhttp.MethodGet && tt.status == stdhttp.StatusOK {
				if got := response.Header.Get("Cache-Control"); got != "no-store" {
					t.Errorf("Cache-Control = %q, want no-store", got)
				}
				var body struct {
					Status string `json:"status"`
				}
				if err := json.NewDecoder(response.Body).Decode(&body); err != nil || body.Status != "OK" {
					t.Errorf("liveness response = %+v, error = %v", body, err)
				}
			}
		})
	}
	transport.CloseIdleConnections()
	cancel()
	select {
	case <-done:
		if serveErr != nil {
			t.Fatal(serveErr)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("HTTP server did not stop")
	}
	if conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second); err == nil {
		conn.Close()
		t.Error("listener still accepts connections after stop")
	}
}

func TestServeReportsBindFailure(t *testing.T) {
	listener := localListener(t)
	addr := listener.Addr().(*net.TCPAddr).AddrPort()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := Serve(ctx, addr, time.Second, nil, server.Policy{}, nil); !errors.Is(err, syscall.EADDRINUSE) {
		t.Errorf("Serve error = %v, want address in use", err)
	}
}

func localListener(t *testing.T) *net.TCPListener {
	t.Helper()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}
