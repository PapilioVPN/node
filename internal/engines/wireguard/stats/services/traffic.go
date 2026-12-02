package services

import (
	"context"
	"sync"
	"time"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/domain"
)

type LinkReader interface {
	ReadInterfaceTraffic(context.Context, string) (domain.LinkTrafficSample, error)
}

type PeerReader interface {
	ReadPeerStats(context.Context, string) ([]domain.PeerStats, error)
	ReadPeerTraffic(context.Context, string, [32]byte) (domain.PeerTrafficSample, error)
}

type Traffic struct {
	name    string
	links   LinkReader
	peers   PeerReader
	managed bool

	peerRead     sync.Mutex
	linkRead     sync.Mutex
	mu           sync.Mutex
	revision     uint64
	resets       map[[32]byte]peerReset
	linkRevision uint64
	linkBase     domain.LinkTrafficSample
}

func NewTraffic(name string, links LinkReader, peers PeerReader, managed bool) *Traffic {
	return &Traffic{name: name, links: links, peers: peers, managed: managed}
}

func (service *Traffic) GetInterfaceTraffic(ctx context.Context, name string) (domain.Counters, error) {
	if name == "" || name != service.name {
		return domain.Counters{}, interfacesdomain.ErrNotFound
	}
	sample, err := service.links.ReadInterfaceTraffic(ctx, name)
	return sample.Counters, err
}

func (service *Traffic) ListPeerStats(ctx context.Context, name string) ([]domain.PeerStats, error) {
	if name == "" || name != service.name {
		return nil, interfacesdomain.ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return service.peers.ReadPeerStats(ctx, name)
}
