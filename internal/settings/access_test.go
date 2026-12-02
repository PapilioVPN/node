package settings

import (
	"crypto/x509"
	"net/url"
	"strings"
	"testing"

	"github.com/PapilioVPN/node/internal/access"
)

const accessConfig = `access:
  controllers:
    - id: spiffe://papilio/core
      allow: [health.check, health.list]
`

func TestLoadAccess(t *testing.T) {
	cfg, err := Load(writeConfig(t, tlsConfig+accessConfig))
	if err != nil {
		t.Fatal(err)
	}
	uri, err := url.Parse("spiffe://papilio/core")
	if err != nil {
		t.Fatal(err)
	}
	chains := [][]*x509.Certificate{{{URIs: []*url.URL{uri}}}}
	if !cfg.Access.Allows(chains, access.HealthCheck) || !cfg.Access.Allows(chains, access.HealthList) ||
		cfg.Access.Allows(chains, access.HealthWatch) {
		t.Fatal("configured grants were not preserved")
	}
}

func TestLoadRejectsInvalidAccess(t *testing.T) {
	for _, tt := range []struct {
		name string
		yaml string
		want string
	}{
		{"plaintext", accessConfig, "requires tls"},
		{"duplicate controller", tlsConfig + accessConfig + "    - id: spiffe://papilio/core\n      allow: [health.watch]\n", "duplicate controller"},
		{"duplicate operation", tlsConfig + strings.Replace(accessConfig, "health.list", "health.check", 1), "duplicate operation"},
		{"unknown operation", tlsConfig + strings.Replace(accessConfig, "health.list", "'*'", 1), "unknown operation"},
		{"missing operations", tlsConfig + "access: {controllers: [{id: 'spiffe://papilio/core'}]}\n", "at least one operation"},
		{"missing ID", tlsConfig + "access: {controllers: [{allow: [health.check]}]}\n", "id must be"},
		{"not a URI", tlsConfig + strings.Replace(accessConfig, "spiffe://papilio/core", "core", 1), "id must be"},
		{"query", tlsConfig + strings.Replace(accessConfig, "/core", "/core?admin", 1), "id must be"},
		{"alias", tlsConfig + strings.Replace(accessConfig, "/core", "/%63ore", 1), "id must be"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeConfig(t, tt.yaml))
			if err == nil || !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), "spiffe://") {
				t.Fatalf("got %v, want sanitized configuration error containing %q", err, tt.want)
			}
		})
	}
}
