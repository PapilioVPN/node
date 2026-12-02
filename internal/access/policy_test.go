package access

import (
	"crypto/x509"
	"net/url"
	"testing"
)

func TestAllowsUsesVerifiedLeaf(t *testing.T) {
	policy, chains := testGrant(t)
	if !policy.Allows(chains, HealthCheck) || policy.Allows(chains, HealthWatch) {
		t.Fatal("only the granted operation should be allowed")
	}
	if policy.Allows(nil, HealthCheck) || policy.Allows([][]*x509.Certificate{{}}, HealthCheck) {
		t.Fatal("missing verified leaf was authorized")
	}
	intermediate := chains[0][0]
	if policy.Allows([][]*x509.Certificate{{{}, intermediate}}, HealthCheck) {
		t.Fatal("the intermediate's identity authorized an unrelated leaf")
	}
}

func BenchmarkAllows(b *testing.B) {
	policy, chains := testGrant(b)
	for _, tt := range []struct {
		name string
		op   Operation
		want bool
	}{
		{"allowed", HealthCheck, true},
		{"denied", HealthWatch, false},
	} {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if policy.Allows(chains, tt.op) != tt.want {
					b.Fatal("unexpected access decision")
				}
			}
		})
	}
}

func testGrant(t testing.TB) (Policy, [][]*x509.Certificate) {
	t.Helper()
	id, err := ParseIdentity("spiffe://papilio/core")
	if err != nil {
		t.Fatal(err)
	}
	policy, err := New([]Grant{{ID: id, Allow: []Operation{HealthCheck}}})
	if err != nil {
		t.Fatal(err)
	}
	chains := [][]*x509.Certificate{{{URIs: []*url.URL{&id.uri}}}}
	return policy, chains
}
