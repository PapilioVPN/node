package services

import (
	"testing"

	"github.com/PapilioVPN/node/internal/settings"
)

func TestRequestTrackingRequiresAuthenticatedTLS(t *testing.T) {
	for _, test := range []struct {
		name, key, cert, clientCA string
		optIn, want               bool
	}{
		{name: "disabled by default", key: "key", cert: "cert"},
		{name: "no TLS", key: "key", optIn: true},
		{name: "no authentication", cert: "cert", optIn: true},
		{name: "API key", key: "key", cert: "cert", optIn: true, want: true},
		{name: "mutual TLS", cert: "cert", clientCA: "ca", optIn: true, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := settings.Management{
				APIKey: test.key, TLS: settings.TLS{CertFile: test.cert, ClientCAFile: test.clientCA},
				RenewLeaseOnAuthRequest: test.optIn,
			}
			if got := NewRequestTracker(config) != nil; got != test.want {
				t.Fatalf("tracking enabled = %v, want %v", got, test.want)
			}
		})
	}
}
