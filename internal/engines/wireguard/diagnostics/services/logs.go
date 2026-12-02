package services

import (
	"context"
	"sync"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/domain"
	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

const historyLimit = 64

const subscriberLimit = 16

type Logs struct {
	name        string
	mu          sync.Mutex
	seq         uint64
	closed      bool
	history     []domain.Event
	subscribers map[*Subscription]struct{}
}

type Subscription struct {
	owner   *Logs
	Context context.Context
	cancel  context.CancelFunc
	queue   chan domain.Event
}

func NewLogs(name string) *Logs {
	return &Logs{name: name, subscribers: make(map[*Subscription]struct{})}
}

func (service *Logs) Publish(kind string) {
	service.mu.Lock()
	defer service.mu.Unlock()
	if service.closed {
		return
	}
	service.seq++
	event := domain.Event{Sequence: service.seq, At: time.Now().UTC(), Kind: kind}
	if len(service.history) == historyLimit {
		copy(service.history, service.history[1:])
		service.history[len(service.history)-1] = event
	} else {
		service.history = append(service.history, event)
	}
	for sub := range service.subscribers {
		select {
		case sub.queue <- event:
		default:
			delete(service.subscribers, sub)
			sub.cancel()
		}
	}
}

func (service *Logs) Subscribe(ctx context.Context, name string) (*Subscription, error) {
	if name == "" || name != service.name {
		return nil, interfacesdomain.ErrNotFound
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if service.closed {
		return nil, interfacesdomain.ErrUnavailable
	}
	if len(service.subscribers) == subscriberLimit {
		return nil, domain.ErrCapacity
	}
	ctx, cancel := context.WithCancel(ctx)
	sub := &Subscription{owner: service, Context: ctx, cancel: cancel, queue: make(chan domain.Event, 2*historyLimit)}
	for _, event := range service.history {
		sub.queue <- event
	}
	service.subscribers[sub] = struct{}{}
	return sub, nil
}

func (sub *Subscription) Next() (domain.Event, error) {
	select {
	case <-sub.Context.Done():
		return domain.Event{}, sub.Context.Err()
	case event := <-sub.queue:
		if err := sub.Context.Err(); err != nil {
			return domain.Event{}, err
		}
		return event, nil
	}
}

func (sub *Subscription) Close() {
	service := sub.owner
	service.mu.Lock()
	defer service.mu.Unlock()
	delete(service.subscribers, sub)
	sub.cancel()
}

func (service *Logs) Close(context.Context) error {
	service.mu.Lock()
	defer service.mu.Unlock()
	service.closed = true
	for sub := range service.subscribers {
		sub.cancel()
	}
	clear(service.subscribers)
	return nil
}
