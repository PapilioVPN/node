package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	membership "github.com/PapilioVPN/node/internal/engines/xray/accounts/services"
	"github.com/PapilioVPN/node/internal/engines/xray/configs/runconfig"
	"github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	"google.golang.org/grpc"
)

const (
	MaxInitialInbounds  = 32
	MaxExcludedInbounds = 1000
)

type AccountInitializer = func(context.Context, string, *grpc.ClientConn, []domain.InboundUsers, []string) (commit func(), err error)

type desiredConfig struct {
	source       []byte
	excluded     []string
	sourceSHA256 string
}

func (d desiredConfig) equal(other desiredConfig) bool {
	return bytes.Equal(d.source, other.source) && slices.Equal(d.excluded, other.excluded)
}

func selectUsers(req domain.StartRequest) ([]domain.InboundUsers, error) {
	if len(req.ConfigJSON) > runconfig.MaxSourceBytes ||
		(req.ConfigJSON != nil && !runconfig.ValidJSONSource(req.ConfigJSON)) ||
		len(req.InitialUsers) > MaxInitialInbounds || len(req.ExcludedInbounds) > MaxExcludedInbounds {
		return nil, domain.ErrInvalidStart
	}
	excluded := make(map[string]struct{}, len(req.ExcludedInbounds))
	for _, tag := range req.ExcludedInbounds {
		if !validInboundTag(tag) {
			return nil, domain.ErrInvalidStart
		}
		excluded[tag] = struct{}{}
	}

	var selected []domain.InboundUsers
	seen := make(map[string]struct{}, len(req.InitialUsers))
	total := 0
	for _, group := range req.InitialUsers {
		total += len(group.Accounts)
		if !validInboundTag(group.InboundTag) || group.Accounts == nil || total > membership.MaxSyncAccounts {
			return nil, domain.ErrInvalidStart
		}
		if _, duplicate := seen[group.InboundTag]; duplicate {
			return nil, domain.ErrInvalidStart
		}
		seen[group.InboundTag] = struct{}{}
		if _, skip := excluded[group.InboundTag]; !skip {
			selected = append(selected, group)
		}
	}
	return selected, nil
}

func validInboundTag(tag string) bool { return len(tag) > 0 && len(tag) <= 1024 }

func (service *Service) Start(ctx context.Context, id string) (domain.Status, error) {
	return service.StartWith(ctx, domain.StartRequest{ID: id})
}

// StartWith serializes execution changes, keeping the candidate private until
// its API and initial account snapshots have been acknowledged.
func (service *Service) StartWith(ctx context.Context, req domain.StartRequest) (domain.Status, error) {
	if err := service.admit(ctx, req.ID); err != nil {
		if !errors.Is(err, domain.ErrNotFound) {
			status, _ := service.GetStatus(req.ID)
			return status, err
		}
		return domain.Status{}, err
	}
	defer service.release()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	unlink := context.AfterFunc(service.shutdown, cancel)
	defer unlink()
	if service.shutdown.Err() != nil {
		cancel()
	}
	action, err := service.start(ctx, req)
	status, _ := service.GetStatus(req.ID)
	status.StartAction = action
	if err == nil && status.State != domain.Ready {
		err = &domain.StartError{Reason: domain.ReadinessFailed, Cause: domain.ErrNotReady}
	}
	if err != nil && service.shutdown.Err() != nil && errors.Is(err, context.Canceled) {
		err = errors.Join(domain.ErrUnavailable, err)
	}
	return status, err
}

func (service *Service) start(ctx context.Context, req domain.StartRequest) (domain.StartAction, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	users, err := selectUsers(req)
	if err != nil {
		return "", err
	}

	service.mu.RLock()
	run, state := service.run, service.state
	var keepAlive time.Duration
	if run != nil {
		keepAlive = run.keepAlive
	}
	service.mu.RUnlock()
	if state == domain.Starting || state == domain.Stopping {
		return "", domain.ErrBusy
	}
	if req.KeepAliveSeconds != nil {
		keepAlive = time.Duration(*req.KeepAliveSeconds) * time.Second
	}

	source := req.ConfigJSON
	if source == nil {
		source, err = runconfig.ReadSource(service.config.ConfigFile, runconfig.MaxLocalSourceBytes)
		if err != nil {
			if run == nil {
				service.mu.Lock()
				service.state = domain.Failed
				service.mu.Unlock()
			}
			return "", &domain.StartError{Reason: domain.LaunchFailed, Cause: err}
		}
	}
	desired := desiredConfig{source: source, excluded: req.ExcludedInbounds}
	action := domain.Started
	if state == domain.Failed {
		action = domain.Recovered
	}
	if run != nil {
		action, err = service.reconcile(ctx, run, desired, keepAlive)
		if err != nil || action == domain.Heartbeat || action == domain.LiveUpdated {
			return action, err
		}
		if err := ctx.Err(); err != nil {
			return action, err
		}
		if err := service.stop(ctx, domain.Stopped); err != nil {
			return action, err
		}
	}
	return action, service.launchReady(ctx, desired.owned(), users, keepAlive)
}

func (d desiredConfig) owned() desiredConfig {
	d.source = bytes.Clone(d.source)
	d.excluded = slices.Clone(d.excluded)
	return d
}

func (d desiredConfig) confirmed() desiredConfig {
	sum := sha256.Sum256(d.source)
	d.sourceSHA256 = hex.EncodeToString(sum[:])
	return d
}
