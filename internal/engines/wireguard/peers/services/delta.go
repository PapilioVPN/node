package services

import (
	"net/netip"
	"slices"

	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

func Key(input []byte) ([32]byte, error) {
	if len(input) != 32 || [32]byte(input) == [32]byte{} {
		return [32]byte{}, domain.ErrInvalid
	}
	return [32]byte(input), nil
}

func PreparePeer(input domain.Input) (domain.Peer, error) {
	key, err := Key(input.PublicKey)
	if err != nil || len(input.AllowedIPs) > domain.MaxAllowedIPs || !validPresharedKey(input.PresharedKey) {
		return domain.Peer{}, domain.ErrInvalid
	}
	desired := domain.Peer{PublicKey: key, AllowedIPs: make([]netip.Prefix, 0, len(input.AllowedIPs))}
	copy(desired.PresharedKey[:], input.PresharedKey)
	for _, raw := range input.AllowedIPs {
		prefix, err := parsePrefix(raw)
		if err != nil || slices.Contains(desired.AllowedIPs, prefix) {
			return domain.Peer{}, domain.ErrInvalid
		}
		desired.AllowedIPs = append(desired.AllowedIPs, prefix)
	}
	return desired, nil
}

func PrepareDelta(input domain.DeltaInput) (domain.Delta, error) {
	count := len(input.Upsert) + len(input.Remove)
	if count == 0 {
		return domain.Delta{}, domain.ErrInvalid
	}
	if count > domain.MaxPeers {
		return domain.Delta{}, domain.ErrTooMany
	}
	var delta domain.Delta
	if len(input.Upsert) != 0 {
		upserts, err := Prepare(input.Upsert)
		if err != nil {
			return domain.Delta{}, err
		}
		delta.Upsert = upserts
	}
	if len(input.Remove) == 0 {
		return delta, nil
	}
	keys := make(map[[32]byte]bool, count)
	for _, peer := range delta.Upsert {
		keys[peer.PublicKey] = true
	}
	delta.Remove = make([][32]byte, 0, len(input.Remove))
	for _, raw := range input.Remove {
		key, err := Key(raw)
		if err != nil || keys[key] {
			return domain.Delta{}, domain.ErrInvalid
		}
		keys[key] = true
		delta.Remove = append(delta.Remove, key)
	}
	return delta, nil
}
