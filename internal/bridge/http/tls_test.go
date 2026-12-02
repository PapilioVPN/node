package http

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	stdhttp "net/http"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/shared/infra"
	"github.com/PapilioVPN/node/internal/testutil"
)

func TestMutualTLS(t *testing.T) {
	pki := testutil.NewPKI(t)
	security, err := infra.LoadTLS(&pki.Files)
	if err != nil {
		t.Fatal(err)
	}
	listener := localListener(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, newApp(), time.Second, security) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("HTTPS server did not stop")
		}
	}()

	wrongRoot := pki.ClientConfig(&pki.Trusted)
	wrongRoot.RootCAs = x509.NewCertPool()
	legacy := pki.ClientConfig(&pki.Trusted)
	legacy.MinVersion, legacy.MaxVersion = tls.VersionTLS12, tls.VersionTLS12
	for _, tt := range []struct {
		name   string
		config *tls.Config
		ok     bool
	}{
		{"trusted", pki.ClientConfig(&pki.Trusted), true},
		{"missing_client_cert", pki.ClientConfig(nil), false},
		{"untrusted_client", pki.ClientConfig(&pki.Untrusted), false},
		{"untrusted_node", wrongRoot, false},
		{"tls_1_2", legacy, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			transport := &stdhttp.Transport{TLSClientConfig: tt.config}
			defer transport.CloseIdleConnections()
			client := &stdhttp.Client{Transport: transport, Timeout: 2 * time.Second}
			response, err := client.Get("https://" + listener.Addr().String() + "/livez")
			if response != nil {
				defer response.Body.Close()
			}
			if !tt.ok {
				var netErr net.Error
				if err == nil {
					t.Error("untrusted request reached the HTTP handler")
				} else if errors.As(err, &netErr) && netErr.Timeout() {
					t.Errorf("unexpected timeout instead of TLS rejection: %v", err)
				}
				return
			}
			if err != nil || response.StatusCode != 200 || response.TLS.Version != tls.VersionTLS13 {
				t.Fatalf("expected liveness over TLS 1.3, got %v, %v", response, err)
			}
		})
	}
}
