package services

import (
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

func TestPrepareRejectsAmbiguousPeerSets(t *testing.T) {
	first := sha256.Sum256([]byte("first peer"))
	second := sha256.Sum256([]byte("second peer"))
	for _, tc := range []struct {
		name  string
		input []domain.Input
		want  error
	}{
		{"no set", nil, domain.ErrInvalid},
		{"oversized set", make([]domain.Input, domain.MaxPeers+1), domain.ErrTooMany},
		{"duplicate key", []domain.Input{{PublicKey: first[:]}, {PublicKey: first[:]}}, domain.ErrInvalid},
		{"duplicate normalized prefix", []domain.Input{
			{PublicKey: first[:], AllowedIPs: []string{"192.0.2.1/24"}},
			{PublicKey: second[:], AllowedIPs: []string{"192.0.2.2/24"}},
		}, domain.ErrInvalid},
		{"incorrect PSK size", []domain.Input{{PublicKey: first[:], PresharedKey: []byte{1}}}, domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Prepare(tc.input); !errors.Is(err, tc.want) {
				t.Fatalf("Prepare returned %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDiffPreservesUnchangedPeerFields(t *testing.T) {
	key := sha256.Sum256([]byte("peer"))
	psk := sha256.Sum256([]byte("fixture PSK"))
	current, err := Prepare([]domain.Input{{PublicKey: key[:], PresharedKey: psk[:], AllowedIPs: []string{"192.0.2.1/32", "fd00::1/128"}}})
	if err != nil {
		t.Fatal(err)
	}
	desired, err := Prepare([]domain.Input{{PublicKey: key[:], AllowedIPs: []string{"fd00::1/128", "192.0.2.1/32"}}})
	if err != nil {
		t.Fatal(err)
	}
	updates, removals, result := Diff(current, desired)
	if result != (domain.Result{Updated: 1}) || len(removals) != 0 || len(updates) != 1 {
		t.Fatalf("unexpected changes: %+v", result)
	}
	if !updates[0].SetPresharedKey || updates[0].PresharedKey != [32]byte{} || updates[0].ReplaceAllowedIPs {
		t.Fatal("clearing the PSK also replaced unrelated fields")
	}
}
