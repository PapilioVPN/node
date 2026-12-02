package services

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/host/domain"
)

// Stats returns the available host observations in a single response.
func Stats(ctx context.Context, sampler *CPUSampler, netSampler *NetworkSampler, storagePath string) (domain.Snapshot, error) {
	snapshot := domain.Snapshot{LogicalCPUs: sampler.LogicalCPUs()}
	seconds, uptimeErr := Uptime(ctx)
	if uptimeErr == nil {
		snapshot.UptimeSeconds = &seconds
	}
	if sample, ok := sampler.Latest(); ok {
		snapshot.CPU = &sample
	}
	if sample, ok := netSampler.Latest(); ok {
		snapshot.Network = &sample
	}
	memorySnapshot, memoryErr := ReadMemory(ctx)
	if memoryErr == nil {
		snapshot.Memory = &memorySnapshot
	}
	storageSnapshot, storageErr := ReadStorage(ctx, storagePath)
	if storageErr == nil {
		snapshot.Storage = &storageSnapshot
	}
	if err := ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	if snapshot == (domain.Snapshot{}) {
		return snapshot, errors.Join(uptimeErr, memoryErr, storageErr)
	}
	return snapshot, nil
}
