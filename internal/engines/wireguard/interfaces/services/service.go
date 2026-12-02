package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	peersdomain "github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
	peers "github.com/PapilioVPN/node/internal/engines/wireguard/peers/services"
	"github.com/PapilioVPN/node/internal/shared/utils"
	"github.com/google/uuid"
)

const OperationTimeout = 2 * time.Second

type Control interface {
	Create(context.Context, domain.Link, domain.Config) (domain.Interface, error)
	Inspect(context.Context, domain.Link) (domain.Interface, error)
	UpdateMTU(context.Context, domain.Link, uint32, uint32) (domain.Interface, error)
	Remove(context.Context, domain.Link) error
}

type PeerTrafficObserver interface {
	ForgetPeerTraffic([32]byte)
	ForgetLinkTraffic()
}

type PeerUsageCapture interface {
	WithPeerRemoval(context.Context, [][32]byte, func() error) error
	WithLinkRemoval(context.Context, bool, func() error) error
}

type LinkRouting interface {
	Apply(context.Context, string, string) error
	Remove(context.Context, string, string) error
}

type Service struct {
	name                string
	control             Control
	peers               PeerControl
	store               CheckpointStore
	traffic             PeerTrafficObserver
	usage               PeerUsageCapture
	publish             func(string)
	reconfigure         func(context.Context, domain.Link, domain.Checkpoint, domain.Config, domain.LiveField) (domain.Interface, error)
	repair              func(context.Context, domain.Link, uint32) (domain.Interface, error)
	routing             LinkRouting
	mu                  sync.Mutex
	owned               domain.Link
	peerState           *peers.State // Protected by mu and bound to the owned execution.
	collectingPeerDelta atomic.Bool
	applied             atomic.Pointer[domain.Checkpoint]
	lease               *managementLease
	leaseInterval       time.Duration
	activity            *utils.LastSeen
	closing             bool
	defaultPeerKey      [32]byte
}

func (service *Service) WithManagementActivity(activity *utils.LastSeen) *Service {
	service.activity = activity
	return service
}

func (service *Service) WithRouting(routing LinkRouting) *Service {
	service.routing = routing
	return service
}

func (service *Service) WithConfiguration(reconfigure func(context.Context, domain.Link, domain.Checkpoint, domain.Config, domain.LiveField) (domain.Interface, error)) *Service {
	service.reconfigure = reconfigure
	return service
}

func (service *Service) WithRepair(repair func(context.Context, domain.Link, uint32) (domain.Interface, error)) *Service {
	service.repair = repair
	return service
}

func (service *Service) WithPeerPresharedKey(key [32]byte) *Service {
	service.defaultPeerKey = key
	return service
}

func (service *Service) WithEvents(publish func(string)) *Service {
	service.publish = publish
	return service
}

func (service *Service) emit(kind string) {
	if service.publish != nil {
		service.publish(kind)
	}
}

func (service *Service) RuntimeSince(ctx context.Context, name string) (time.Time, error) {
	if name == "" || name != service.name {
		return time.Time{}, domain.ErrNotFound
	}
	if !service.mu.TryLock() {
		return time.Time{}, domain.ErrBusy
	}
	defer service.mu.Unlock()
	current := service.applied.Load()
	if current == nil {
		return time.Time{}, domain.ErrUnavailable
	}
	observed, err := service.control.Inspect(ctx, current.Link)
	if err != nil {
		return time.Time{}, err
	}
	if !current.Matches(observed) {
		return time.Time{}, domain.ErrUnavailable
	}
	return current.StartedAt, nil
}

func (service *Service) CheckApplied(ctx context.Context, name string) error {
	if name == "" || name != service.name {
		return domain.ErrNotFound
	}
	if service.applied.Load() == nil {
		return domain.ErrUnavailable
	}
	return ctx.Err()
}

// WithPeerTraffic binds observation invalidation during module composition.
func (service *Service) WithPeerTraffic(observer PeerTrafficObserver) *Service {
	service.traffic = observer
	return service
}

// WithPeerUsage binds pre-removal accounting during module composition.
func (service *Service) WithPeerUsage(capture PeerUsageCapture) *Service {
	service.usage = capture
	return service
}

func New(name string, control Control, peerControl PeerControl, store CheckpointStore) *Service {
	return &Service{name: name, control: control, peers: peerControl, store: store}
}

func (service *Service) Start(ctx context.Context, name string, source []byte) (domain.Interface, error) {
	return service.StartWithLease(ctx, name, source, nil)
}

func (service *Service) StartWithLease(ctx context.Context, name string, source []byte, seconds *uint32) (result domain.Interface, err error) {
	if name != service.name {
		return domain.Interface{}, domain.ErrNotFound
	}
	if len(source) > MaxConfigBytes {
		return domain.Interface{}, domain.ErrTooLarge
	}
	if !service.mu.TryLock() {
		return domain.Interface{}, domain.ErrBusy
	}
	defer service.mu.Unlock()
	if service.closing {
		return domain.Interface{}, domain.ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, OperationTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return domain.Interface{}, err
	}
	interval := service.leaseInterval
	if seconds != nil {
		interval = time.Duration(*seconds) * time.Second
	}
	defer func() {
		if err == nil {
			result.KeepAliveExpiresAt = service.refreshLease(interval)
		}
	}()
	sum := sha256.Sum256(source)
	digest := hex.EncodeToString(sum[:])
	if current := service.applied.Load(); current != nil {
		if current.SHA256 != digest {
			return service.applyLive(ctx, current, source, digest)
		}
		observed, inspectErr := service.control.Inspect(ctx, current.Link)
		if errors.Is(inspectErr, domain.ErrNotFound) {
			config, err := parseConfigWithPeerKey(source, service.defaultPeerKey)
			if err != nil {
				return domain.Interface{}, err
			}
			if err := service.removeOwned(ctx, false); err != nil {
				return domain.Interface{}, err
			}
			result, err := service.create(ctx, name, digest, config)
			result.Recreated = err == nil
			return result, err
		}
		if inspectErr != nil {
			return domain.Interface{}, inspectErr
		}
		if !current.Matches(observed) {
			if service.repair == nil || !current.Owns(observed) {
				return domain.Interface{}, domain.ErrUnavailable
			}
			observed, err = service.repair(ctx, current.Link, current.MTU)
			if err != nil {
				return domain.Interface{}, err
			}
			if !current.Matches(observed) {
				return domain.Interface{}, domain.ErrUnavailable
			}
			service.emit("interface_repaired")
		}
		observed.AppliedSHA256 = digest
		return observed, nil
	}
	if service.owned.Alias != "" {
		return domain.Interface{}, domain.ErrConflict
	}
	config, err := parseConfigWithPeerKey(source, service.defaultPeerKey)
	if err != nil {
		return domain.Interface{}, err
	}
	return service.create(ctx, name, digest, config)
}

func (service *Service) create(ctx context.Context, name, digest string, config domain.Config) (domain.Interface, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return domain.Interface{}, err
	}
	link := domain.Link{Name: name, Alias: "papiliovpn-node:" + id.String()}
	if err := service.save(domain.Checkpoint{Link: link}); err != nil {
		return domain.Interface{}, err
	}
	result, err := service.control.Create(ctx, link, config)
	if errors.Is(err, domain.ErrConflict) {
		return domain.Interface{}, errors.Join(err, service.clear())
	}
	link.Index = result.Index
	service.owned = link
	accepted := domain.Checkpoint{Link: link, SHA256: digest, MTU: config.MTU, Fixed: config.Fixed(), StartedAt: time.Now().UTC()}
	if err == nil && service.routing != nil {
		err = service.routing.Apply(ctx, link.Name, link.Alias)
	}
	if err == nil {
		err = service.save(accepted)
	}
	if err != nil {
		service.emit("start_failed")
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		cleanupErr := service.remove(cleanupCtx)
		return domain.Interface{}, errors.Join(err, cleanupErr)
	}
	service.applied.Store(&accepted)
	if len(config.InitialPeers) > 0 {
		service.peerState = peers.NewState(peersdomain.Snapshot{PublicKey: config.PublicKey(), Peers: config.InitialPeers})
	}
	service.emit("started")
	result.AppliedSHA256 = digest
	return result, nil
}

func (service *Service) applyLive(ctx context.Context, current *domain.Checkpoint, source []byte, digest string) (domain.Interface, error) {
	config, err := parseConfigWithPeerKey(source, service.defaultPeerKey)
	if err != nil {
		return domain.Interface{}, err
	}
	field := current.LiveField(config)
	if field == domain.LiveConflict {
		return domain.Interface{}, domain.ErrConflict
	}
	var result domain.Interface
	if field == domain.LiveMTU {
		result, err = service.control.UpdateMTU(ctx, current.Link, current.MTU, config.MTU)
	} else if service.reconfigure != nil {
		result, err = service.reconfigure(ctx, current.Link, *current, config, field)
	} else {
		return domain.Interface{}, domain.ErrConflict
	}
	if errors.Is(err, domain.ErrUnconfirmed) {
		service.applied.Store(nil)
	}
	if err != nil {
		return domain.Interface{}, err
	}
	accepted := domain.Checkpoint{Link: current.Link, SHA256: digest, MTU: config.MTU, Fixed: config.Fixed(), StartedAt: current.StartedAt}
	if err := service.save(accepted); err != nil {
		service.applied.Store(nil)
		return domain.Interface{}, errors.Join(domain.ErrUnconfirmed, err)
	}
	service.applied.Store(&accepted)
	if field&domain.LivePrivateKey != 0 {
		service.peerState = nil
	}
	service.emit("configuration_applied")
	result.AppliedSHA256 = digest
	return result, nil
}

func (service *Service) AppliedHash(link domain.Interface) string {
	current := service.applied.Load()
	if current != nil && current.Matches(link) {
		return current.SHA256
	}
	return ""
}

func (service *Service) Stop(ctx context.Context, name string) error {
	if name != service.name {
		return domain.ErrNotFound
	}
	if !service.mu.TryLock() {
		return domain.ErrBusy
	}
	defer service.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, OperationTimeout)
	defer cancel()
	if service.owned.Alias == "" {
		if _, err := service.control.Inspect(ctx, domain.Link{Name: name}); errors.Is(err, domain.ErrNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		return domain.ErrConflict
	}
	return service.remove(ctx)
}

func (service *Service) Close(ctx context.Context) error {
	service.mu.Lock()
	service.closing = true
	watch := service.lease
	if watch != nil {
		watch.cancel()
	}
	service.peerState = nil
	var err error
	if service.store == nil && service.owned.Alias != "" {
		err = service.remove(ctx)
	}
	service.mu.Unlock()
	if watch != nil {
		<-watch.done
	}
	return err
}

func (service *Service) remove(ctx context.Context) error {
	return service.removeOwned(ctx, true)
}

func (service *Service) removeOwned(ctx context.Context, captureFinal bool) error {
	service.peerState = nil
	remove := func() error { return service.control.Remove(ctx, service.owned) }
	var err error
	if service.usage != nil && service.applied.Load() != nil {
		err = service.usage.WithLinkRemoval(ctx, captureFinal, remove)
	} else {
		err = remove()
	}
	if service.traffic != nil {
		service.traffic.ForgetLinkTraffic()
	}
	if err == nil || errors.Is(err, domain.ErrConflict) {
		service.applied.Store(nil)
		service.refreshLease(0)
		if service.routing != nil {
			if routeErr := service.routing.Remove(ctx, service.owned.Name, service.owned.Alias); routeErr != nil {
				service.emit("stop_failed")
				return errors.Join(err, routeErr)
			}
		}
		if clearErr := service.clear(); clearErr != nil {
			return errors.Join(err, clearErr)
		}
		service.owned = domain.Link{}
	}
	if err == nil {
		service.emit("stopped")
	} else {
		service.emit("stop_failed")
	}
	return err
}
