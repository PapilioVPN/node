package server

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net/url"
)

// Operation names a permission independently of its transport.
type Operation string

const (
	HealthCheck  Operation = "health.check"
	HealthList   Operation = "health.list"
	HealthWatch  Operation = "health.watch"
	HostStats    Operation = "host.stats.read"
	BackendStats Operation = "backend.stats.read"
	TrafficRead  Operation = "traffic.stats.read"
	TrafficReset Operation = "traffic.stats.reset"
)

// Identity is the canonical URI SAN of a controller.
type Identity struct{ uri url.URL }

// ParseIdentity validates a configured URI once, before listeners start.
func ParseIdentity(raw string) (Identity, error) {
	uri, err := url.Parse(raw)
	if err != nil || uri.Scheme == "" || uri.Host == "" || uri.User != nil ||
		uri.RawPath != "" || uri.RawQuery != "" || uri.ForceQuery || uri.Fragment != "" ||
		uri.String() != raw {
		return Identity{}, errors.New("id must be a canonical absolute URI with authority and no user info, query or fragment")
	}
	return Identity{uri: *uri}, nil
}

// Grant binds one identity to its explicitly permitted operations.
type Grant struct {
	ID    Identity
	Allow []Operation
}

// Policy is immutable after construction. Its zero value denies every operation.
type Policy struct {
	grants map[Identity]map[Operation]struct{}
}

// New validates and indexes grants for use by all TLS transports.
func New(grants []Grant) (Policy, error) {
	policy := Policy{grants: make(map[Identity]map[Operation]struct{}, len(grants))}
	for i, grant := range grants {
		if grant.ID == (Identity{}) {
			return Policy{}, fmt.Errorf("controller %d: id must be a valid URI", i+1)
		}
		if _, exists := policy.grants[grant.ID]; exists {
			return Policy{}, fmt.Errorf("controller %d: duplicate controller", i+1)
		}
		if len(grant.Allow) == 0 {
			return Policy{}, fmt.Errorf("controller %d: at least one operation is required", i+1)
		}
		allow := make(map[Operation]struct{}, len(grant.Allow))
		for _, op := range grant.Allow {
			switch op {
			case HealthCheck, HealthList, HealthWatch, HostStats, BackendStats, TrafficRead, TrafficReset:
			default:
				return Policy{}, fmt.Errorf("controller %d: unknown operation", i+1)
			}
			if _, exists := allow[op]; exists {
				return Policy{}, fmt.Errorf("controller %d: duplicate operation", i+1)
			}
			allow[op] = struct{}{}
		}
		policy.grants[grant.ID] = allow
	}
	return policy, nil
}

// Allows uses only the leaf of the TLS-verified chain, never unverified peer data.
func (p Policy) Allows(chains [][]*x509.Certificate, op Operation) bool {
	if len(p.grants) == 0 || len(chains) == 0 || len(chains[0]) == 0 {
		return false
	}
	uris := chains[0][0].URIs
	if len(uris) != 1 {
		return false
	}
	_, ok := p.grants[Identity{uri: *uris[0]}][op]
	return ok
}

// Has reports whether any configured controller may use an operation.
func (p Policy) Has(op Operation) bool {
	for _, ops := range p.grants {
		if _, ok := ops[op]; ok {
			return true
		}
	}
	return false
}
