package services

import (
	"context"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

type StatusReader interface {
	Read(context.Context, string) (domain.Interface, error)
}

type Status struct {
	name              string
	reader            StatusReader
	appliedHash       func(domain.Interface) string
	readConfiguration func(context.Context, domain.Interface) (domain.Configuration, error)
	readLease         func(domain.Interface) time.Time
	versions          domain.Versions
}

func NewStatus(name string, reader StatusReader, appliedHash func(domain.Interface) string, readConfiguration func(context.Context, domain.Interface) (domain.Configuration, error)) *Status {
	return &Status{name: name, reader: reader, appliedHash: appliedHash, readConfiguration: readConfiguration}
}

func (service *Status) WithObservation(versions domain.Versions, readLease func(domain.Interface) time.Time) *Status {
	service.versions = versions
	service.readLease = readLease
	return service
}

func (service *Status) Versions() domain.Versions { return service.versions }

func (service *Status) GetStatus(ctx context.Context, name string, includeConfiguration bool) (domain.Interface, error) {
	if name == "" || name != service.name {
		return domain.Interface{}, domain.ErrNotFound
	}
	result, err := service.reader.Read(ctx, name)
	if err != nil {
		return domain.Interface{}, err
	}
	if includeConfiguration {
		configuration, err := service.readConfiguration(ctx, result)
		if err != nil {
			return domain.Interface{}, err
		}
		result.Configuration = &configuration
	}
	if service.appliedHash != nil {
		result.AppliedSHA256 = service.appliedHash(result)
	}
	if service.readLease != nil {
		result.KeepAliveExpiresAt = service.readLease(result)
	}
	result.Versions = service.versions
	return result, nil
}
