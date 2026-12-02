package services

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

func TestManagedPeerStateReadsAfterAnUnconfirmedWrite(t *testing.T) {
	first, second := [32]byte{1}, [32]byte{2}
	control := &peerControlFixture{snapshot: domain.Snapshot{PublicKey: [32]byte{9}}}
	service := New("wg0", nil, control, nil)
	service.applied.Store(&interfacesdomain.Checkpoint{Link: interfacesdomain.Link{Name: "wg0", Index: 3, Alias: "fixture"}})
	put := func(key [32]byte, prefix string) (domain.Result, error) {
		return service.UpsertPeer(t.Context(), "wg0", domain.Input{PublicKey: key[:], AllowedIPs: []string{prefix}})
	}
	if got, err := put(first, "192.0.2.1/32"); err != nil || got.Added != 1 {
		t.Fatalf("first peer = %+v, %v", got, err)
	}
	if got, err := put(first, "192.0.2.1/32"); err != nil || got != (domain.Result{}) || control.reads != 1 || control.writes != 1 {
		t.Fatalf("replay = %+v, %v with %d reads and %d writes", got, err, control.reads, control.writes)
	}
	if _, err := put(second, "192.0.2.1/32"); !errors.Is(err, domain.ErrPrefixConflict) || control.writes != 1 {
		t.Fatalf("conflicting claim = %v, writes = %d", err, control.writes)
	}
	control.loseAck = true
	if _, err := put(first, "192.0.2.2/32"); !errors.Is(err, domain.ErrUnconfirmed) {
		t.Fatalf("unacknowledged update = %v", err)
	}
	if got, err := put(first, "192.0.2.2/32"); err != nil || got != (domain.Result{}) || control.reads != 2 || control.writes != 2 {
		t.Fatalf("recovery = %+v, %v with %d reads and %d writes", got, err, control.reads, control.writes)
	}
	if _, err := put(second, "192.0.2.2/32"); !errors.Is(err, domain.ErrPrefixConflict) {
		t.Fatalf("recovered prefix claim = %v", err)
	}
	if got, err := put(second, "192.0.2.1/32"); err != nil || got.Added != 1 || control.reads != 2 {
		t.Fatalf("released prefix = %+v, %v with %d reads", got, err, control.reads)
	}
}

func TestManagedPeerStateRecoversAPartialDelta(t *testing.T) {
	first, second := [32]byte{1}, [32]byte{2}
	prefix := netip.MustParsePrefix("192.0.2.1/32")
	control := &peerControlFixture{snapshot: domain.Snapshot{PublicKey: [32]byte{9}, Peers: []domain.Peer{
		{PublicKey: first, AllowedIPs: []netip.Prefix{prefix}},
	}}}
	service := New("wg0", nil, control, nil)
	service.applied.Store(&interfacesdomain.Checkpoint{Link: interfacesdomain.Link{Name: "wg0", Index: 3, Alias: "fixture"}})
	delta := domain.DeltaInput{Upsert: []domain.Input{{PublicKey: second[:], AllowedIPs: []string{prefix.String()}}}, Remove: [][]byte{first[:]}}
	control.loseAck = true
	if _, err := service.ApplyPeerDelta(t.Context(), "wg0", delta); !errors.Is(err, domain.ErrUnconfirmed) {
		t.Fatalf("partial delta returned %v", err)
	}
	if got, err := service.ApplyPeerDelta(t.Context(), "wg0", delta); err != nil || got != (domain.Result{Added: 1}) || control.reads != 2 {
		t.Fatalf("retry = %+v, %v with %d reads", got, err, control.reads)
	}
	if got, err := service.ApplyPeerDelta(t.Context(), "wg0", delta); err != nil || got != (domain.Result{}) || control.reads != 2 || control.writes != 2 {
		t.Fatalf("replay = %+v, %v with %d reads and %d writes", got, err, control.reads, control.writes)
	}
}

func TestManagedFullSyncReplaysAndReconciles(t *testing.T) {
	first, second := [32]byte{1}, [32]byte{2}
	prefix := netip.MustParsePrefix("192.0.2.1/32")
	control := &peerControlFixture{snapshot: domain.Snapshot{PublicKey: [32]byte{9}, Peers: []domain.Peer{
		{PublicKey: first, AllowedIPs: []netip.Prefix{prefix}}, {PublicKey: second},
	}}}
	service := New("wg0", nil, control, nil)
	service.applied.Store(&interfacesdomain.Checkpoint{Link: interfacesdomain.Link{Name: "wg0", Index: 3, Alias: "fixture"}})
	input := []domain.Input{{PublicKey: first[:], AllowedIPs: []string{prefix.String()}}}
	if got, err := service.SyncPeers(t.Context(), "wg0", input, false); err != nil || got != (domain.Result{Removed: 1}) {
		t.Fatalf("initial sync = %+v, %v", got, err)
	}
	control.snapshot.Peers[0].AllowedIPs = []netip.Prefix{netip.MustParsePrefix("192.0.2.2/32")}
	if got, err := service.SyncPeers(t.Context(), "wg0", input, false); err != nil || got != (domain.Result{}) || control.reads != 1 || control.writes != 1 {
		t.Fatalf("managed replay = %+v, %v, reads %d, writes %d", got, err, control.reads, control.writes)
	}
	if got, err := service.SyncPeers(t.Context(), "wg0", input, true); err != nil || got != (domain.Result{Updated: 1}) || control.reads != 2 {
		t.Fatalf("reconcile = %+v, %v, reads %d", got, err, control.reads)
	}
	if got, err := service.SyncPeers(t.Context(), "wg0", []domain.Input{}, false); err != nil || got != (domain.Result{Removed: 1}) || control.reads != 2 {
		t.Fatalf("managed clear = %+v, %v, reads %d", got, err, control.reads)
	}
}

type peerControlFixture struct {
	snapshot      domain.Snapshot
	reads, writes int
	loseAck       bool
	linkError     error
}

func (control *peerControlFixture) CheckPeerLink(context.Context, interfacesdomain.Link) error {
	return control.linkError
}

func TestPeerSourceReplayChecksOwnershipAndInvalidates(t *testing.T) {
	key := [32]byte{1}
	control := &peerControlFixture{snapshot: domain.Snapshot{PublicKey: [32]byte{9}}}
	service := New("wg0", nil, control, nil)
	service.applied.Store(&interfacesdomain.Checkpoint{Link: interfacesdomain.Link{Name: "wg0", Index: 3, Alias: "fixture"}})
	input := []domain.Input{{PublicKey: key[:], AllowedIPs: []string{"192.0.2.1/32"}}}
	decodes := 0
	sync := func(source string) (domain.Result, error) {
		return service.SyncPeerSource(t.Context(), "wg0", []byte(source), func(body []byte) ([]domain.Input, bool, error) {
			decodes++
			return input, string(body) == "reconcile", nil
		})
	}
	if got, err := sync("managed"); err != nil || got.Added != 1 {
		t.Fatalf("initial sync = %+v, %v", got, err)
	}
	if got, err := sync("managed"); err != nil || got != (domain.Result{}) || decodes != 1 {
		t.Fatalf("replay = %+v, %v, decodes %d", got, err, decodes)
	}
	if err := service.RemovePeer(t.Context(), "wg0", key[:]); err != nil {
		t.Fatal(err)
	}
	if got, err := sync("managed"); err != nil || got.Added != 1 || decodes != 2 {
		t.Fatalf("sync after remove = %+v, %v, decodes %d", got, err, decodes)
	}
	for range 2 {
		if _, err := sync("reconcile"); err != nil {
			t.Fatal(err)
		}
	}
	if control.reads != 3 || decodes != 4 {
		t.Fatalf("reconciliation took %d reads and %d decodes", control.reads, decodes)
	}
	if _, err := sync("managed"); err != nil {
		t.Fatal(err)
	}
	control.linkError = interfacesdomain.ErrNotFound
	if _, err := sync("managed"); !errors.Is(err, interfacesdomain.ErrNotFound) || decodes != 5 {
		t.Fatalf("replay after ownership loss = %v, decodes %d", err, decodes)
	}
	control.linkError = nil
	if _, err := sync("managed"); err != nil || control.reads != 4 || decodes != 6 {
		t.Fatalf("recovery = %v, reads %d, decodes %d", err, control.reads, decodes)
	}
}

func (control *peerControlFixture) ReadPeerSet(context.Context, interfacesdomain.Link) (domain.Snapshot, error) {
	control.reads++
	return control.snapshot, nil
}

func (control *peerControlFixture) WritePeerChanges(ctx context.Context, link interfacesdomain.Link, updates, removals []domain.Change) error {
	for _, changes := range [][]domain.Change{removals, updates} {
		for _, change := range changes {
			if err := control.WritePeer(ctx, link, change); err != nil {
				return err
			}
		}
	}
	return nil
}

func (control *peerControlFixture) WritePeer(_ context.Context, _ interfacesdomain.Link, change domain.Change) error {
	control.writes++
	peer := change.Peer
	peer.AllowedIPs = append([]netip.Prefix(nil), peer.AllowedIPs...)
	index := len(control.snapshot.Peers)
	for i := range control.snapshot.Peers {
		if control.snapshot.Peers[i].PublicKey == peer.PublicKey {
			index = i
			break
		}
	}
	switch {
	case change.Remove && index < len(control.snapshot.Peers):
		control.snapshot.Peers = append(control.snapshot.Peers[:index], control.snapshot.Peers[index+1:]...)
	case change.Remove:
	case index == len(control.snapshot.Peers):
		control.snapshot.Peers = append(control.snapshot.Peers, peer)
	default:
		control.snapshot.Peers[index] = peer
	}
	if control.loseAck {
		control.loseAck = false
		return context.DeadlineExceeded
	}
	return nil
}
