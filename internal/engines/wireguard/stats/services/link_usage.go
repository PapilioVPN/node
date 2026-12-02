package services

import (
	"context"
	"errors"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/domain"
)

func (service *Traffic) GetInterfaceUsage(ctx context.Context, name string) (domain.Counters, error) {
	return service.readInterfaceUsage(ctx, name, false)
}

func (service *Traffic) ResetInterfaceUsage(ctx context.Context, name string) (domain.Counters, error) {
	return service.readInterfaceUsage(ctx, name, true)
}

func (service *Traffic) readInterfaceUsage(ctx context.Context, name string, reset bool) (domain.Counters, error) {
	if name == "" || name != service.name {
		return domain.Counters{}, interfacesdomain.ErrNotFound
	}
	if reset && !service.managed {
		return domain.Counters{}, domain.ErrLinkResetDisabled
	}
	if !service.linkRead.TryLock() {
		return domain.Counters{}, interfacesdomain.ErrBusy
	}
	defer service.linkRead.Unlock()

	service.mu.Lock()
	revision := service.linkRevision
	service.mu.Unlock()
	sample, err := service.links.ReadInterfaceTraffic(ctx, name)
	service.mu.Lock()
	defer service.mu.Unlock()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.Counters{}, ctxErr
	}
	if revision != service.linkRevision {
		return domain.Counters{}, interfacesdomain.ErrBusy
	}
	if err != nil {
		if errors.Is(err, interfacesdomain.ErrNotFound) {
			service.linkBase = domain.LinkTrafficSample{}
		}
		return domain.Counters{}, err
	}
	base := service.linkBase
	if base.Index == 0 || sample.Index != base.Index || sample.Alias != base.Alias ||
		sample.RXBytes < base.RXBytes || sample.TXBytes < base.TXBytes {
		service.linkBase = sample
		return domain.Counters{}, nil
	}
	if reset {
		service.linkBase = sample
	}
	return domain.Counters{RXBytes: sample.RXBytes - base.RXBytes, TXBytes: sample.TXBytes - base.TXBytes}, nil
}
