//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"

	"github.com/PapilioVPN/node/v2/internal/grpcapi/nodev1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

type maintRelay struct {
	nodev1.UnimplementedMaintenanceServer
	upstream nodev1.MaintenanceClient
	pin      []byte
}

func (s maintRelay) authorized(ctx context.Context) bool {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return false
	}
	info, ok := p.AuthInfo.(credentials.TLSInfo)
	if !ok || len(info.State.VerifiedChains) == 0 || len(info.State.PeerCertificates) == 0 {
		return false
	}
	sum := sha256.Sum256(info.State.PeerCertificates[0].Raw)
	return subtle.ConstantTimeCompare(sum[:], s.pin) == 1
}

func (s maintRelay) Start(ctx context.Context, req *nodev1.MaintRequest) (*nodev1.MaintOperation, error) {
	if !s.authorized(ctx) {
		return nil, status.Error(codes.PermissionDenied, "maintenance client certificate required")
	}
	ctx, cancel := context.WithTimeout(ctx, relayTimeout)
	defer cancel()
	return s.upstream.Start(ctx, req)
}

func (s maintRelay) Get(ctx context.Context, req *nodev1.MaintID) (*nodev1.MaintOperation, error) {
	if !s.authorized(ctx) {
		return nil, status.Error(codes.PermissionDenied, "maintenance client certificate required")
	}
	ctx, cancel := context.WithTimeout(ctx, relayTimeout)
	defer cancel()
	return s.upstream.Get(ctx, req)
}
