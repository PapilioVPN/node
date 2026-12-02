package services

import (
	"context"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
)

const keepAliveGrace = 5 * time.Second

// refreshLeaseLocked runs under mu and control. A single joined watchdog owns
// the timer, and rechecks expiry under control before stopping an execution.
func (service *Service) refreshLeaseLocked(run *execution, interval time.Duration) {
	run.keepAlive = interval
	run.expiresAt = time.Time{}
	if interval > 0 {
		run.expiresAt = time.Now().Add(interval + keepAliveGrace)
		if service.leaseDone == nil {
			service.leaseDone = make(chan struct{})
			go service.watchLease(service.leaseDone)
		}
	}
	service.wakeLease()
}

func (service *Service) wakeLease() {
	select {
	case service.leaseChanged <- struct{}{}:
	default:
	}
}

func (service *Service) leaseExpiryLocked() time.Time {
	if service.state != domain.Ready {
		return time.Time{}
	}
	expiry := service.run.expiresAt
	window := service.run.keepAlive + keepAliveGrace
	if !expiry.IsZero() && window > 0 {
		if seen := service.activity.Latest(); !seen.IsZero() {
			if next := seen.Add(window); next.After(expiry) {
				return next
			}
		}
	}
	return expiry
}

func (service *Service) watchLease(done chan<- struct{}) {
	defer close(done)
	for {
		service.mu.RLock()
		expiry := service.leaseExpiryLocked()
		service.mu.RUnlock()

		var timer *time.Timer
		var elapsed <-chan time.Time
		if !expiry.IsZero() {
			timer = time.NewTimer(time.Until(expiry))
			elapsed = timer.C
		}
		select {
		case <-service.shutdown.Done():
			if timer != nil {
				timer.Stop()
			}
			return
		case <-service.leaseChanged:
			if timer != nil {
				timer.Stop()
			}
		case <-elapsed:
			service.expireLease()
		}
	}
}

func (service *Service) expireLease() {
	if err := service.control.Acquire(service.shutdown, 1); err != nil {
		return
	}
	defer service.release()
	service.mu.RLock()
	expiry := service.leaseExpiryLocked()
	stale := !expiry.IsZero() && !time.Now().Before(expiry)
	service.mu.RUnlock()
	if stale {
		ctx, cancel := context.WithTimeout(service.shutdown, time.Second)
		defer cancel()
		// stop and the process waiter publish the observed state even if the
		// bounded join runs out of time.
		_ = service.stop(ctx, domain.Stopped)
	}
}
