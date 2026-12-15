//go:build linux

package main

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PapilioVPN/node/v2/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type relayFixture struct{ nodev1.UnimplementedHostServer }

func (relayFixture) Health(context.Context, *emptypb.Empty) (*nodev1.HealthResponse, error) {
	return &nodev1.HealthResponse{NodeVersion: "fixture", Ready: true}, nil
}

func TestConnectorAuthenticatesAndRelaysOnlyHealth(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("", "node-relay-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "host.sock")
	local, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	nodev1.RegisterHostServer(server, relayFixture{})
	go func() { _ = server.Serve(local) }()
	defer server.Stop()

	ca, key := connectorCertificate(t, dir, "ca", nil, nil, nil)
	connectorCertificate(t, dir, "server", ca, key, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth})
	connectorCertificate(t, dir, "client", ca, key, []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth})
	r, w := io.Pipe()
	defer r.Close()
	done := make(chan error, 1)
	go func() {
		err := connector(ctx, []string{
			"-listen", "127.0.0.1:0", "-grpc-socket", socket, "-tls-cert", filepath.Join(dir, "server.pem"),
			"-tls-key", filepath.Join(dir, "server.key"), "-client-ca", filepath.Join(dir, "ca.pem"),
		}, w)
		_ = w.CloseWithError(err)
		done <- err
	}()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	address, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	address, ok := strings.CutPrefix(strings.TrimSpace(address), "Main Node health connector listening on ")
	if !ok {
		t.Fatalf("unexpected connector output %q", address)
	}

	roots := x509.NewCertPool()
	roots.AddCert(ca)
	cert, err := tls.LoadX509KeyPair(filepath.Join(dir, "client.pem"), filepath.Join(dir, "client.key"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name       string
		identity   string
		clientCert []tls.Certificate
	}{
		{name: "accepted", clientCert: []tls.Certificate{cert}},
		{name: "missing client certificate"},
		{name: "wrong server identity", identity: "other.example", clientCert: []tls.Certificate{cert}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
				RootCAs: roots, Certificates: tt.clientCert, ServerName: tt.identity, MinVersion: tls.VersionTLS12,
			})))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			got, err := nodev1.NewHostClient(conn).Health(ctx, &emptypb.Empty{})
			if tt.name != "accepted" {
				if err == nil {
					t.Fatal("invalid TLS identity received a health reply")
				}
				return
			}
			if err != nil || !got.GetReady() || got.GetNodeVersion() != "fixture" {
				t.Fatalf("relayed health = %v, %v", got, err)
			}
			if _, err := nodev1.NewGeoIPClient(conn).Clear(ctx, &nodev1.GeoIPInterfaces{}); status.Code(err) != codes.Unimplemented {
				t.Fatalf("GeoIP Clear on the connector: %v", err)
			}
		})
	}
}

func connectorCertificate(t *testing.T, dir, name string, issuer *x509.Certificate, signer *ecdsa.PrivateKey, usage []x509.ExtKeyUsage) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{
		SerialNumber: new(big.Int).SetBytes([]byte(name)), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: usage, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	if issuer == nil {
		cert.IsCA, cert.BasicConstraintsValid = true, true
		cert.KeyUsage |= x509.KeyUsageCertSign
		issuer, signer = cert, key
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, issuer, &key.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	for suffix, value := range map[string]pem.Block{
		"pem": {Type: "CERTIFICATE", Bytes: der}, "key": {Type: "PRIVATE KEY", Bytes: keyDER},
	} {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s.%s", name, suffix)), pem.EncodeToMemory(&value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return parsed, key
}
