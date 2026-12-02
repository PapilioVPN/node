package services

import (
	"net/netip"
	"slices"

	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
)

func Prepare(input []domain.Input) ([]domain.Peer, error) {
	if input == nil {
		return nil, domain.ErrInvalid
	}
	if len(input) > domain.MaxPeers {
		return nil, domain.ErrTooMany
	}
	prefixCount := 0
	for _, item := range input {
		if len(item.AllowedIPs) > domain.MaxAllowedIPs {
			return nil, domain.ErrInvalid
		}
		prefixCount += len(item.AllowedIPs)
	}
	desired := make([]domain.Peer, len(input))
	keys := make(map[[32]byte]bool, len(input))
	prefixes := make(map[netip.Prefix]bool, prefixCount)
	addresses := make([]netip.Prefix, 0, prefixCount)
	for i, item := range input {
		key, err := Key(item.PublicKey)
		if err != nil || !validPresharedKey(item.PresharedKey) {
			return nil, domain.ErrInvalid
		}
		peer := &desired[i]
		peer.PublicKey = key
		if keys[peer.PublicKey] {
			return nil, domain.ErrInvalid
		}
		keys[peer.PublicKey] = true
		copy(peer.PresharedKey[:], item.PresharedKey)
		start := len(addresses)
		for _, raw := range item.AllowedIPs {
			prefix, err := parsePrefix(raw)
			if err != nil {
				return nil, domain.ErrInvalid
			}
			if prefixes[prefix] {
				return nil, domain.ErrInvalid
			}
			prefixes[prefix] = true
			addresses = append(addresses, prefix)
		}
		peer.AllowedIPs = addresses[start:len(addresses):len(addresses)]
	}
	return desired, nil
}

func Diff(current, desired []domain.Peer) (updates, removals []domain.Change, result domain.Result) {
	if samePeerOrder(current, desired) {
		return nil, nil, result
	}
	byKey := make(map[[32]byte]int, len(current))
	for i := range current {
		byKey[current[i].PublicKey] = i
	}
	for i := range desired {
		next := &desired[i]
		index, exists := byKey[next.PublicKey]
		if !exists {
			result.Added++
			updates = append(updates, peerChange(nil, *next))
			continue
		}
		delete(byKey, next.PublicKey)
		change := peerChange(&current[index], *next)
		if change.ReplaceAllowedIPs || change.SetPresharedKey {
			result.Updated++
			updates = append(updates, change)
		}
	}
	for key := range byKey {
		result.Removed++
		removals = append(removals, domain.Change{Peer: domain.Peer{PublicKey: key}, Remove: true})
	}
	return updates, removals, result
}

func samePeerOrder(current, desired []domain.Peer) bool {
	return slices.EqualFunc(current, desired, func(before, next domain.Peer) bool {
		return before.PublicKey == next.PublicKey && before.PresharedKey == next.PresharedKey &&
			samePrefixes(before.AllowedIPs, next.AllowedIPs)
	})
}

func validPresharedKey(key []byte) bool { return len(key) == 0 || len(key) == 32 }

func parsePrefix(raw string) (netip.Prefix, error) {
	prefix, err := netip.ParsePrefix(raw)
	if err != nil || prefix.Addr().Is4In6() {
		return netip.Prefix{}, domain.ErrInvalid
	}
	return prefix.Masked(), nil
}

func peerChange(before *domain.Peer, next domain.Peer) domain.Change {
	if before == nil {
		return domain.Change{Peer: next, ReplaceAllowedIPs: true, SetPresharedKey: next.PresharedKey != [32]byte{}}
	}
	return domain.Change{Peer: next, ReplaceAllowedIPs: !samePrefixes(before.AllowedIPs, next.AllowedIPs), SetPresharedKey: before.PresharedKey != next.PresharedKey}
}

func samePrefixes(a, b []netip.Prefix) bool {
	if len(a) != len(b) {
		return false
	}
	if slices.Equal(a, b) {
		return true
	}
	for _, prefix := range a {
		if !slices.Contains(b, prefix) {
			return false
		}
	}
	return true
}
