package services

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

type CheckpointStore interface {
	Load() (domain.Checkpoint, error)
	Save(domain.Checkpoint) error
	Clear() error
}

// Recover runs before the management listeners open. An ownership intent
// allows Stop to clean up a partially created link without attesting a config.
func (service *Service) Recover(ctx context.Context) error {
	if service.store == nil {
		return nil
	}
	checkpoint, err := service.store.Load()
	if err != nil || checkpoint.Link.Alias == "" {
		return err
	}
	if checkpoint.Link.Name != service.name {
		return errors.New("wireguard state belongs to another configured interface")
	}
	link, err := service.control.Inspect(ctx, checkpoint.Link)
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrConflict) {
		if service.routing != nil {
			if routeErr := service.routing.Remove(ctx, checkpoint.Link.Name, checkpoint.Link.Alias); routeErr != nil {
				return routeErr
			}
		}
		return service.clear()
	}
	if err != nil {
		return err
	}
	service.owned = checkpoint.Link
	service.owned.Index = link.Index
	if checkpoint.SHA256 != "" && checkpoint.Matches(link) {
		if service.routing != nil {
			if routeErr := service.routing.Apply(ctx, checkpoint.Link.Name, checkpoint.Link.Alias); routeErr != nil {
				return routeErr
			}
		}
		service.applied.Store(&checkpoint)
		service.emit("recovered")
	}
	return nil
}

func (service *Service) save(checkpoint domain.Checkpoint) error {
	if service.store == nil {
		return nil
	}
	return service.store.Save(checkpoint)
}

func (service *Service) clear() error {
	if service.store == nil {
		return nil
	}
	return service.store.Clear()
}
