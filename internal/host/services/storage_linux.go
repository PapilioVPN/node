package services

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/PapilioVPN/node/internal/host/domain"
	"golang.org/x/sys/unix"
)

func ReadStorage(ctx context.Context, path string) (domain.StorageSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return domain.StorageSnapshot{}, err
	}
	var stats unix.Statfs_t
	statErr := unix.Statfs(path, &stats)
	if err := ctx.Err(); err != nil {
		return domain.StorageSnapshot{}, err
	}
	if statErr != nil {
		return domain.StorageSnapshot{}, fmt.Errorf("stat Linux filesystem: %w", statErr)
	}
	return storageSnapshot(path, stats)
}

func storageSnapshot(path string, stats unix.Statfs_t) (domain.StorageSnapshot, error) {
	blockSize := stats.Frsize
	if blockSize == 0 {
		blockSize = stats.Bsize
	}
	if blockSize <= 0 || stats.Bfree > stats.Blocks || stats.Bavail > stats.Blocks {
		return domain.StorageSnapshot{}, errors.New("invalid Linux filesystem capacity counters")
	}
	bytesPerBlock := uint64(blockSize)
	if stats.Blocks > math.MaxUint64/bytesPerBlock {
		return domain.StorageSnapshot{}, errors.New("Linux filesystem capacity overflows a byte count")
	}
	return domain.StorageSnapshot{
		Path:           path,
		TotalBytes:     stats.Blocks * bytesPerBlock,
		UsedBytes:      (stats.Blocks - stats.Bfree) * bytesPerBlock,
		AvailableBytes: stats.Bavail * bytesPerBlock,
		ReadOnly:       stats.Flags&unix.ST_RDONLY != 0,
	}, nil
}
