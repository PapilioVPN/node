package services

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/configs/liveupdate"
	"github.com/PapilioVPN/node/internal/engines/xray/configs/runconfig"
	validation "github.com/PapilioVPN/node/internal/engines/xray/configs/services"
	"github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
)

func (service *Service) reconcile(ctx context.Context, run *execution, desired desiredConfig, keepAlive time.Duration) (domain.StartAction, error) {
	healthCtx, cancel := context.WithTimeout(ctx, time.Second)
	healthErr := service.health(healthCtx, run.conn)
	cancel()
	if err := ctx.Err(); err != nil {
		return "", err
	}

	same := run.desired.equal(desired)
	if healthErr == nil && same {
		if service.refreshRunning(run, run.desired, keepAlive) {
			return domain.Heartbeat, nil
		}
		return domain.Recovered, nil
	}
	if !same {
		if err := service.checkCandidate(ctx, desired.source); err != nil {
			return "", err
		}
	}
	if healthErr != nil || !service.isCurrent(run) {
		return domain.Recovered, nil
	}
	return service.tryLiveUpdate(ctx, run, desired, keepAlive)
}

func (service *Service) checkCandidate(ctx context.Context, source []byte) error {
	checkCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	issue, err := validation.CheckStartSource(checkCtx, service.config.Executable, service.config.RuntimeDirectory, source)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if issue != nil {
		return &domain.StartError{Reason: domain.ConfigRejected, Cause: errors.Join(domain.ErrInvalidStart, err)}
	}
	if err != nil {
		return &domain.StartError{Reason: domain.ConfigCheckFailed, Cause: err}
	}
	return nil
}

func (service *Service) tryLiveUpdate(ctx context.Context, run *execution, desired desiredConfig, keepAlive time.Duration) (domain.StartAction, error) {
	if !slices.Equal(run.desired.excluded, desired.excluded) ||
		len(run.desired.source) > runconfig.MaxSourceBytes || len(desired.source) > runconfig.MaxSourceBytes ||
		!run.child.executableMatches(service.config.Executable) {
		return domain.Restarted, nil
	}
	plan, compatible := liveupdate.BuildPlan(run.desired.source, desired.source)
	if !compatible {
		return domain.Restarted, nil
	}

	changeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	change, err := plan.Prepare(changeCtx, service.config.Executable, service.config.RuntimeDirectory, desired.source)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return domain.RestartedAfterLiveFailure, nil
	}
	if !run.child.executableMatches(service.config.Executable) {
		return domain.Restarted, nil
	}

	if err := run.routingWrites.Acquire(changeCtx, 1); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", domain.ErrBusy
	}
	defer run.routingWrites.Release(1)
	if !service.isCurrent(run) {
		return domain.Recovered, nil
	}
	if run.routingUncertain {
		return domain.Restarted, nil
	}
	attempted, err := change.Apply(context.WithValue(changeCtx, configurationWriteKey{}, run), run.conn)
	if err == nil {
		if service.refreshRunning(run, desired.owned().confirmed(), keepAlive) {
			return domain.LiveUpdated, nil
		}
		return domain.Recovered, nil
	}
	if !attempted {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return domain.RestartedAfterLiveFailure, nil
	}

	// A rejected or unacknowledged step may follow earlier effects. Retire
	// the old execution even if the request that began the change is gone.
	cleanupCtx, cancelCleanup := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelCleanup()
	stopErr := service.stop(cleanupCtx, domain.Failed)
	if stopErr != nil || ctx.Err() != nil {
		return domain.LiveUpdateFailed, &domain.StartError{Reason: domain.LiveApplyFailed, Cause: errors.Join(err, stopErr, ctx.Err())}
	}
	return domain.RestartedAfterLiveFailure, nil
}

func (service *Service) isCurrent(run *execution) bool {
	service.mu.RLock()
	defer service.mu.RUnlock()
	return service.run == run && service.state == domain.Ready
}

func (service *Service) refreshRunning(run *execution, desired desiredConfig, keepAlive time.Duration) bool {
	service.mu.Lock()
	defer service.mu.Unlock()
	if service.run != run || service.state != domain.Ready {
		return false
	}
	run.desired = desired
	service.refreshLeaseLocked(run, keepAlive)
	return true
}
