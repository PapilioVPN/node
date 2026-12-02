package services

import (
	"context"
	"errors"
	"time"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	peersdomain "github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/domain"
)

type peerReset struct {
	base domain.Counters
	last domain.PeerTrafficSample
}

func (service *Traffic) GetPeerTraffic(ctx context.Context, name string, key []byte) (domain.Counters, error) {
	return service.readPeerTraffic(ctx, name, key, false)
}

func (service *Traffic) ResetPeerTraffic(ctx context.Context, name string, key []byte) (domain.Counters, error) {
	return service.readPeerTraffic(ctx, name, key, true)
}

func (service *Traffic) readPeerTraffic(ctx context.Context, name string, key []byte, reset bool) (domain.Counters, error) {
	if len(key) != 32 || [32]byte(key) == [32]byte{} {
		return domain.Counters{}, domain.ErrInvalidPeerKey
	}
	if name == "" || name != service.name {
		return domain.Counters{}, interfacesdomain.ErrNotFound
	}
	if reset && !service.managed {
		return domain.Counters{}, domain.ErrResetDisabled
	}
	if !service.peerRead.TryLock() {
		return domain.Counters{}, interfacesdomain.ErrBusy
	}
	defer service.peerRead.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// A removal can finish while the socket is reading. Reject a sample that
	// crossed that boundary before it can restore an obsolete reset baseline.
	publicKey := [32]byte(key)
	service.mu.Lock()
	revision := service.revision
	service.mu.Unlock()
	sample, err := service.peers.ReadPeerTraffic(ctx, name, publicKey)
	if canceled := ctx.Err(); canceled != nil {
		return domain.Counters{}, canceled
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if revision != service.revision {
		return domain.Counters{}, interfacesdomain.ErrBusy
	}
	if err != nil {
		if errors.Is(err, domain.ErrPeerNotFound) {
			delete(service.resets, publicKey)
		}
		return domain.Counters{}, err
	}
	previous, exists := service.resets[publicKey]
	if exists && (sample.LinkIndex != previous.last.LinkIndex || sample.RXBytes < previous.last.RXBytes || sample.TXBytes < previous.last.TXBytes) {
		delete(service.resets, publicKey)
		previous, exists = peerReset{}, false
	}
	result := domain.Counters{RXBytes: sample.RXBytes - previous.base.RXBytes, TXBytes: sample.TXBytes - previous.base.TXBytes}
	if reset {
		if !exists && len(service.resets) >= peersdomain.MaxPeers {
			return domain.Counters{}, domain.ErrResetCapacity
		}
		if service.resets == nil {
			service.resets = make(map[[32]byte]peerReset)
		}
		service.resets[publicKey] = peerReset{base: sample.Counters, last: sample}
	} else if exists {
		previous.last = sample
		service.resets[publicKey] = previous
	}
	return result, nil
}

func (service *Traffic) ForgetPeerTraffic(key [32]byte) {
	service.mu.Lock()
	defer service.mu.Unlock()
	service.revision++
	delete(service.resets, key)
}

func (service *Traffic) ForgetLinkTraffic() {
	service.mu.Lock()
	defer service.mu.Unlock()
	service.revision++
	clear(service.resets)
	service.linkRevision++
	service.linkBase = domain.LinkTrafficSample{}
}
