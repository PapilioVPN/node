package services

import (
	"context"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

const leaseGrace = 5 * time.Second

type managementLease struct {
	cancel  context.CancelFunc
	changed chan struct{}
	done    chan struct{}
}

// refreshLease runs with the lifecycle owner held. A disabled lease does not
// allocate a watchdog or a new confirmed status on the heartbeat path.
func (service *Service) refreshLease(interval time.Duration) time.Time {
	var expiry time.Time
	current := service.applied.Load()
	if current != nil && interval != 0 {
		expiry = time.Now().Add(interval + leaseGrace)
		if service.lease == nil {
			ctx, cancel := context.WithCancel(context.Background())
			watch := &managementLease{cancel: cancel, changed: make(chan struct{}, 1), done: make(chan struct{})}
			service.lease = watch
			go service.watchLease(ctx, watch)
		}
	}
	service.leaseInterval = interval
	if current != nil && !current.LeaseExpiresAt.Equal(expiry) {
		next := *current
		next.LeaseExpiresAt = expiry
		next.LeaseWindow = interval + leaseGrace
		service.applied.Store(&next)
	}
	if service.lease != nil {
		select {
		case service.lease.changed <- struct{}{}:
		default:
		}
	}
	return expiry
}

func (service *Service) LeaseExpiresAt(link domain.Interface) time.Time {
	current := service.applied.Load()
	if current != nil && current.Matches(link) {
		return service.leaseExpiry(current)
	}
	return time.Time{}
}

func (service *Service) leaseExpiry(current *domain.Checkpoint) time.Time {
	if current == nil {
		return time.Time{}
	}
	expiry := current.LeaseExpiresAt
	if !expiry.IsZero() && current.LeaseWindow > 0 {
		if seen := service.activity.Latest(); !seen.IsZero() {
			if next := seen.Add(current.LeaseWindow); next.After(expiry) {
				return next
			}
		}
	}
	return expiry
}

func (service *Service) watchLease(ctx context.Context, watch *managementLease) {
	defer close(watch.done)
	for {
		var timer *time.Timer
		var elapsed <-chan time.Time
		if expiry := service.leaseExpiry(service.applied.Load()); !expiry.IsZero() {
			timer = time.NewTimer(time.Until(expiry))
			elapsed = timer.C
		}
		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return
		case <-watch.changed:
			if timer != nil {
				timer.Stop()
			}
		case <-elapsed:
			if !service.expireLease(ctx) {
				timer := time.NewTimer(250 * time.Millisecond)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-watch.changed:
					timer.Stop()
				case <-timer.C:
				}
			}
		}
	}
}

func (service *Service) expireLease(ctx context.Context) bool {
	service.mu.Lock()
	defer service.mu.Unlock()
	expiry := service.leaseExpiry(service.applied.Load())
	if ctx.Err() != nil || expiry.IsZero() || time.Now().Before(expiry) {
		return true
	}
	stopCtx, cancel := context.WithTimeout(ctx, OperationTimeout)
	defer cancel()
	if err := service.remove(stopCtx); err != nil {
		return false
	}
	service.emit("keep_alive_expired")
	return true
}
