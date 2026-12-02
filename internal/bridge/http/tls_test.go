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

	"github.com/PapilioVPN/node/internal/access"
	"github.com/PapilioVPN/node/internal/shared/infra"
	"github.com/PapilioVPN/node/internal/testutil"
)

func TestMutualTLS(t *testing.T) {
	pki := testutil.NewPKI(t)
	address := startTLS(t, pki, access.Policy{})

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
			response, err := client.Get("https://" + address + "/livez")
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
			if err != nil || response.StatusCode != 403 || response.TLS.Version != tls.VersionTLS13 {
				t.Fatalf("expected denial without a grant over TLS 1.3, got %v, %v", response, err)
			}
		})
	}
}

func TestHTTPSGrants(t *testing.T) {
	pki := testutil.NewPKI(t)
	id, err := access.ParseIdentity(testutil.CoreID)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := access.New([]access.Grant{{ID: id, Allow: []access.Operation{access.HealthCheck}}})
	if err != nil {
		t.Fatal(err)
	}
	address := startTLS(t, pki, policy)
	for _, tt := range []struct {
		name string
		cert *tls.Certificate
		want int
	}{
		{"allowed", &pki.Trusted, stdhttp.StatusOK},
		{"different identity", &pki.Observer, stdhttp.StatusForbidden},
		{"common name only", &pki.NoID, stdhttp.StatusForbidden},
		{"multiple identities", &pki.Ambiguous, stdhttp.StatusForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			transport := &stdhttp.Transport{TLSClientConfig: pki.ClientConfig(tt.cert)}
			defer transport.CloseIdleConnections()
			client := &stdhttp.Client{Transport: transport, Timeout: 2 * time.Second}
			for _, method := range []string{stdhttp.MethodGet, stdhttp.MethodHead} {
				req, err := stdhttp.NewRequestWithContext(t.Context(), method, "https://"+address+"/livez", nil)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("X-Controller-ID", testutil.CoreID)
				response, err := client.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				response.Body.Close()
				if response.StatusCode != tt.want || response.Header.Get("Cache-Control") != "no-store" {
					t.Errorf("%s status = %d, cache = %q, want %d and no-store", method,
						response.StatusCode, response.Header.Get("Cache-Control"), tt.want)
				}
			}
		})
	}
}

func startTLS(t *testing.T, pki testutil.PKI, policy access.Policy) string {
	t.Helper()
	security, err := infra.LoadTLS(&pki.Files)
	if err != nil {
		t.Fatal(err)
	}
	listener := localListener(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, newApp(&policy), time.Second, security) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("HTTPS server did not stop")
		}
	})
	return listener.Addr().String()
}
