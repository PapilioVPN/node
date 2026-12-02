package services

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	peersdomain "github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
	peers "github.com/PapilioVPN/node/internal/engines/wireguard/peers/services"
)

// PeerControl reads and applies changes to the kernel link under the lifecycle
// owner's serialization. Read and write calls follow a successful link check.
type PeerControl interface {
	CheckPeerLink(context.Context, domain.Link) error
	ReadPeerSet(context.Context, domain.Link) (peersdomain.Snapshot, error)
	WritePeer(context.Context, domain.Link, peersdomain.Change) error
	WritePeerChanges(context.Context, domain.Link, []peersdomain.Change, []peersdomain.Change) error
}

func (service *Service) SyncPeers(ctx context.Context, name string, input []peersdomain.Input, reconcile bool) (peersdomain.Result, error) {
	return service.syncPeers(ctx, name, input, reconcile, [32]byte{})
}

// SyncPeerSource can reuse an identical, previously accepted full sync on the
// same confirmed peer state. Reconciliation requests always decode and read the kernel.
func (service *Service) SyncPeerSource(ctx context.Context, name string, source []byte, decode func([]byte) ([]peersdomain.Input, bool, error)) (peersdomain.Result, error) {
	fingerprint := sha256.Sum256(source)
	if matched, err := service.replayPeerSync(ctx, name, fingerprint); matched {
		return peersdomain.Result{}, err
	}
	input, reconcile, err := decode(source)
	if err != nil {
		return peersdomain.Result{}, err
	}
	return service.syncPeers(ctx, name, input, reconcile, fingerprint)
}

func (service *Service) replayPeerSync(ctx context.Context, name string, fingerprint [32]byte) (bool, error) {
	if name != service.name || !service.mu.TryLock() {
		return false, nil
	}
	defer service.mu.Unlock()
	current := service.applied.Load()
	if current == nil || service.peerState == nil || !service.peerState.MatchesSync(fingerprint) {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, OperationTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return true, err
	}
	return true, service.checkPeerLink(ctx, current.Link)
}

func (service *Service) syncPeers(ctx context.Context, name string, input []peersdomain.Input, reconcile bool, fingerprint [32]byte) (peersdomain.Result, error) {
	return service.withPeerLink(ctx, name, func(ctx context.Context, link domain.Link) (peersdomain.Result, error) {
		desired, err := peers.Prepare(withDefaultPeerKeys(input, &service.defaultPeerKey))
		if err != nil {
			return peersdomain.Result{}, err
		}
		if err := service.checkPeerLink(ctx, link); err != nil {
			return peersdomain.Result{}, err
		}
		state := service.peerState
		if reconcile || state == nil {
			result, err := service.syncLivePeerSet(ctx, link, desired)
			if err == nil && !reconcile {
				service.peerState.MarkSync(fingerprint)
			}
			return result, err
		}
		updates, removals, result, err := state.PlanSync(desired)
		if err != nil {
			return peersdomain.Result{}, err
		}
		if err := service.writePeerChanges(ctx, link, updates, removals); err != nil {
			return peersdomain.Result{}, err
		}
		state.CommitDelta(updates, removals)
		state.MarkSync(fingerprint)
		return result, nil
	})
}

func (service *Service) syncLivePeerSet(ctx context.Context, link domain.Link, desired []peersdomain.Peer) (peersdomain.Result, error) {
	service.peerState = nil
	snapshot, err := service.peers.ReadPeerSet(ctx, link)
	if err != nil {
		return peersdomain.Result{}, err
	}
	for _, peer := range desired {
		if peer.PublicKey == snapshot.PublicKey {
			return peersdomain.Result{}, peersdomain.ErrInvalid
		}
	}
	updates, removals, result := peers.Diff(snapshot.Peers, desired)
	if err := service.writePeerChanges(ctx, link, updates, removals); err != nil {
		return peersdomain.Result{}, err
	}
	service.peerState = peers.NewState(peersdomain.Snapshot{PublicKey: snapshot.PublicKey, Peers: desired})
	return result, nil
}

func (service *Service) UpsertPeer(ctx context.Context, name string, input peersdomain.Input) (peersdomain.Result, error) {
	return service.withPeerLink(ctx, name, func(ctx context.Context, link domain.Link) (peersdomain.Result, error) {
		if len(input.PresharedKey) == 0 && service.defaultPeerKey != [32]byte{} {
			input.PresharedKey = service.defaultPeerKey[:]
		}
		desired, err := peers.PreparePeer(input)
		if err != nil {
			return peersdomain.Result{}, err
		}
		state, err := service.confirmedPeers(ctx, link)
		if err != nil {
			return peersdomain.Result{}, err
		}
		change, result, err := state.PlanPeer(desired)
		if err != nil {
			return peersdomain.Result{}, err
		}
		if err := ctx.Err(); err != nil {
			return peersdomain.Result{}, err
		}
		if result == (peersdomain.Result{}) {
			return result, nil
		}
		if err := service.writePeer(ctx, link, change); err != nil {
			return peersdomain.Result{}, err
		}
		state.CommitPeer(change)
		return result, nil
	})
}

func (service *Service) RemovePeer(ctx context.Context, name string, input []byte) error {
	_, err := service.withPeerLink(ctx, name, func(ctx context.Context, link domain.Link) (peersdomain.Result, error) {
		key, err := peers.Key(input)
		if err != nil {
			return peersdomain.Result{}, err
		}
		if err := service.checkPeerLink(ctx, link); err != nil {
			return peersdomain.Result{}, err
		}
		change := peersdomain.Change{Peer: peersdomain.Peer{PublicKey: key}, Remove: true}
		if err := service.writePeer(ctx, link, change); err != nil {
			return peersdomain.Result{}, err
		}
		if service.peerState != nil {
			service.peerState.Delete(key)
		}
		return peersdomain.Result{}, nil
	})
	return err
}

func (service *Service) ApplyPeerDelta(ctx context.Context, name string, input peersdomain.DeltaInput) (peersdomain.Result, error) {
	return service.withPeerLink(ctx, name, func(ctx context.Context, link domain.Link) (peersdomain.Result, error) {
		input.Upsert = withDefaultPeerKeys(input.Upsert, &service.defaultPeerKey)
		delta, err := peers.PrepareDelta(input)
		if err != nil {
			return peersdomain.Result{}, err
		}
		state, err := service.confirmedPeers(ctx, link)
		if err != nil {
			return peersdomain.Result{}, err
		}
		updates, removals, result, err := state.PlanDelta(delta)
		if err != nil {
			return peersdomain.Result{}, err
		}
		if err := service.writePeerChanges(ctx, link, updates, removals); err != nil {
			return peersdomain.Result{}, err
		}
		state.CommitDelta(updates, removals)
		return result, nil
	})
}

func withDefaultPeerKeys(input []peersdomain.Input, key *[32]byte) []peersdomain.Input {
	if *key == [32]byte{} || len(input) == 0 || len(input) > peersdomain.MaxPeers {
		return input
	}
	result := slices.Clone(input)
	for i := range result {
		if len(result[i].PresharedKey) == 0 {
			result[i].PresharedKey = key[:]
		}
	}
	return result
}

func (service *Service) confirmedPeers(ctx context.Context, link domain.Link) (*peers.State, error) {
	if err := service.checkPeerLink(ctx, link); err != nil {
		return nil, err
	}
	if service.peerState == nil {
		snapshot, err := service.peers.ReadPeerSet(ctx, link)
		if err != nil {
			return nil, err
		}
		service.peerState = peers.NewState(snapshot)
	}
	return service.peerState, nil
}

func (service *Service) checkPeerLink(ctx context.Context, link domain.Link) error {
	if err := service.peers.CheckPeerLink(ctx, link); err != nil {
		service.peerState = nil
		return err
	}
	return nil
}

func (service *Service) writePeer(ctx context.Context, link domain.Link, change peersdomain.Change) error {
	var err error
	if change.Remove && service.usage != nil {
		keys := [1][32]byte{change.Peer.PublicKey}
		err = service.usage.WithPeerRemoval(ctx, keys[:], func() error {
			return service.peers.WritePeer(ctx, link, change)
		})
	} else {
		err = service.peers.WritePeer(ctx, link, change)
	}
	if change.Remove && service.traffic != nil {
		service.traffic.ForgetPeerTraffic(change.Peer.PublicKey)
	}
	if err != nil {
		service.peerState = nil
		service.emit("peer_write_failed")
		return errors.Join(peersdomain.ErrUnconfirmed, err)
	}
	service.emit("peers_applied")
	return nil
}

func (service *Service) writePeerChanges(ctx context.Context, link domain.Link, updates, removals []peersdomain.Change) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(updates)+len(removals) == 0 {
		return nil
	}
	var err error
	if len(removals) != 0 && service.usage != nil {
		keys := make([][32]byte, len(removals))
		for i, removal := range removals {
			keys[i] = removal.Peer.PublicKey
		}
		err = service.usage.WithPeerRemoval(ctx, keys, func() error {
			return service.peers.WritePeerChanges(ctx, link, updates, removals)
		})
	} else {
		err = service.peers.WritePeerChanges(ctx, link, updates, removals)
	}
	if service.traffic != nil {
		for _, removal := range removals {
			service.traffic.ForgetPeerTraffic(removal.Peer.PublicKey)
		}
	}
	if err != nil {
		service.peerState = nil
		service.emit("peer_write_failed")
		return errors.Join(peersdomain.ErrUnconfirmed, err)
	}
	service.emit("peers_applied")
	return nil
}

func (service *Service) withPeerLink(ctx context.Context, name string, operation func(context.Context, domain.Link) (peersdomain.Result, error)) (peersdomain.Result, error) {
	if name != service.name {
		return peersdomain.Result{}, domain.ErrNotFound
	}
	if !service.mu.TryLock() {
		return peersdomain.Result{}, domain.ErrBusy
	}
	defer service.mu.Unlock()
	current := service.applied.Load()
	if current == nil {
		return peersdomain.Result{}, domain.ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, OperationTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return peersdomain.Result{}, err
	}
	return operation(ctx, current.Link)
}
