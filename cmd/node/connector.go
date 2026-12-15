//go:build linux

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/PapilioVPN/node/v2/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

type hostRelay struct {
	nodev1.UnimplementedHostServer
	upstream nodev1.HostClient
}

const relayTimeout = 4 * time.Second

func (s hostRelay) Health(ctx context.Context, req *emptypb.Empty) (*nodev1.HealthResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, relayTimeout)
	defer cancel()
	return s.upstream.Health(ctx, req)
}

func (s hostRelay) Info(ctx context.Context, req *emptypb.Empty) (*nodev1.InfoResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, relayTimeout)
	defer cancel()
	return s.upstream.Info(ctx, req)
}

func (s hostRelay) Stats(ctx context.Context, req *emptypb.Empty) (*nodev1.StatsResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, relayTimeout)
	defer cancel()
	return s.upstream.Stats(ctx, req)
}

func connector(ctx context.Context, args []string, progress io.Writer) error {
	flags := flag.NewFlagSet("node connector", flag.ContinueOnError)
	flags.SetOutput(progress)
	addr := flags.String("listen", "127.0.0.1:9443", "TCP address for the management listener")
	socket := flags.String("grpc-socket", "/run/papiliovpn-node/host-grpc.sock", "absolute path to the private Main Node gRPC socket")
	certPath := flags.String("tls-cert", "", "PEM server certificate chain")
	keyPath := flags.String("tls-key", "", "PEM server private key")
	caPath := flags.String("client-ca", "", "PEM CA bundle for Worker client certificates")
	maintPin := flags.String("maint-client-sha256", "", "optional SHA-256 fingerprint of the privileged Worker leaf certificate")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || !filepath.IsAbs(*socket) {
		return errors.New("connector requires flags and an absolute Unix socket path")
	}
	if *certPath == "" || *keyPath == "" || *caPath == "" {
		return errors.New("connector requires tls-cert, tls-key and client-ca")
	}
	var pin []byte
	if *maintPin != "" {
		var err error
		pin, err = hex.DecodeString(*maintPin)
		if err != nil || len(pin) != 32 {
			return errors.New("maintenance client fingerprint must be a SHA-256 digest")
		}
	}
	cert, err := tls.LoadX509KeyPair(*certPath, *keyPath)
	if err != nil {
		return fmt.Errorf("load connector certificate: %w", err)
	}
	ca, err := os.ReadFile(*caPath)
	if err != nil {
		return fmt.Errorf("read Worker CA bundle: %w", err)
	}
	clients := x509.NewCertPool()
	if !clients.AppendCertsFromPEM(ca) {
		return errors.New("Worker CA bundle contains no certificates")
	}

	upstream, err := grpc.NewClient("unix://"+*socket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer upstream.Close()
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", *addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	server := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(&tls.Config{
			MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert},
			ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: clients,
		})),
		grpc.MaxRecvMsgSize(4<<10), grpc.ConnectionTimeout(5*time.Second),
	)
	nodev1.RegisterHostServer(server, hostRelay{upstream: nodev1.NewHostClient(upstream)})
	if pin != nil {
		nodev1.RegisterMaintenanceServer(server, maintRelay{upstream: nodev1.NewMaintenanceClient(upstream), pin: pin})
	}
	stop := context.AfterFunc(ctx, server.Stop)
	defer stop()
	fmt.Fprintf(progress, "Main Node health connector listening on %s\n", listener.Addr())
	err = server.Serve(listener)
	if errors.Is(err, grpc.ErrServerStopped) && ctx.Err() != nil {
		return nil
	}
	return err
}
