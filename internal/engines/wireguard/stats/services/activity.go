package services

import (
	"context"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/domain"
)

func (service *Accounting) PeerActivity(ctx context.Context, name string, key []byte) (domain.Activity, error) {
	if len(key) != 32 || [32]byte(key) == [32]byte{} {
		return domain.Activity{}, domain.ErrInvalidPeerKey
	}
	if err := service.check(ctx, name); err != nil {
		return domain.Activity{}, err
	}
	value, ok := service.activity.Load([32]byte(key))
	if !ok {
		return domain.Activity{}, nil
	}
	observed := value.(domain.Activity)
	observed.Active = observed.LastActive.After(time.Now().Add(-activeWindow))
	return observed, nil
}

func (service *Accounting) publishActivity(row domain.PeerStats, at time.Time, advanced bool) {
	value, _ := service.activity.Load(row.PublicKey)
	current, _ := value.(domain.Activity)
	next := current
	if advanced {
		next.LastActive = at
	}
	if !next.LastActive.IsZero() && (advanced || current.Endpoint != row.EndpointIP) {
		next.Endpoint = row.EndpointIP
		service.activity.Store(row.PublicKey, next)
	}
}
