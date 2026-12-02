// Package testutil provides fixtures shared by the transport tests.
package testutil

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/settings"
)

const (
	CoreID     = "spiffe://papilio/core"
	ObserverID = "spiffe://papilio/observer"
)

// PKI contains isolated Node and controller test credentials.
type PKI struct {
	Files     settings.TLS
	Trusted   tls.Certificate
	Untrusted tls.Certificate
	Observer  tls.Certificate
	NoID      tls.Certificate
	Ambiguous tls.Certificate
	nodeRoots *x509.CertPool
}

// NewPKI creates a Node CA, a controller CA and an independent untrusted CA.
func NewPKI(t testing.TB) PKI {
	t.Helper()
	nodeCA := newCA(t, "Node CA")
	controllerCA := newCA(t, "Controller CA")
	foreignCA := newCA(t, "Foreign CA")
	server := nodeCA.issue(t, x509.ExtKeyUsageServerAuth)
	root, err := x509.ParseCertificate(nodeCA.der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(root)
	dir := t.TempDir()
	key, err := x509.MarshalPKCS8PrivateKey(server.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	return PKI{
		Files: settings.TLS{
			CertFile:     writePEM(t, dir, "node.pem", "CERTIFICATE", server.Certificate[0]),
			KeyFile:      writePEM(t, dir, "node.key", "PRIVATE KEY", key),
			ClientCAFile: writePEM(t, dir, "controllers.pem", "CERTIFICATE", controllerCA.der),
		},
		Trusted:   controllerCA.issue(t, x509.ExtKeyUsageClientAuth, CoreID),
		Untrusted: foreignCA.issue(t, x509.ExtKeyUsageClientAuth, CoreID),
		Observer:  controllerCA.issue(t, x509.ExtKeyUsageClientAuth, ObserverID),
		NoID:      controllerCA.issue(t, x509.ExtKeyUsageClientAuth),
		Ambiguous: controllerCA.issue(t, x509.ExtKeyUsageClientAuth, CoreID, ObserverID),
		nodeRoots: roots,
	}
}

// ClientConfig verifies Node and presents the selected fixture certificate.
func (p PKI) ClientConfig(cert *tls.Certificate) *tls.Config {
	config := &tls.Config{RootCAs: p.nodeRoots, MinVersion: tls.VersionTLS13}
	if cert != nil {
		// Present even an untrusted certificate instead of filtering by CA locally.
		config.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return cert, nil
		}
	}
	return config
}

type testCA struct {
	cert *x509.Certificate
	key  ed25519.PrivateKey
	der  []byte
}

func newCA(t testing.TB, name string) testCA {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	cert := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             now.Add(-time.Minute),
		NotAfter:              now.Add(time.Hour),
		BasicConstraintsValid: true,
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	return testCA{cert: cert, key: key, der: der}
}

func (ca testCA) issue(t testing.TB, usage x509.ExtKeyUsage, ids ...string) tls.Certificate {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{
		SerialNumber: new(big.Int).SetBytes(pub[:16]),
		NotBefore:    ca.cert.NotBefore,
		NotAfter:     ca.cert.NotAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
	}
	if usage == x509.ExtKeyUsageServerAuth {
		cert.IPAddresses = []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback}
	} else {
		cert.Subject.CommonName = CoreID
	}
	for _, id := range ids {
		uri, err := url.Parse(id)
		if err != nil {
			t.Fatal(err)
		}
		cert.URIs = append(cert.URIs, uri)
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, ca.cert, pub, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func writePEM(t testing.TB, dir, name, kind string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
