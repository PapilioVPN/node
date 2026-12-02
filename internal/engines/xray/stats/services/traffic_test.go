package services

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/xray/stats/domain"
)

type counterStub struct {
	list  func(context.Context, domain.TrafficRequest) ([]domain.Counter, error)
	clear func(context.Context, domain.Scope, domain.Counter) (int64, bool, error)
}

func (s counterStub) Traffic(ctx context.Context, req domain.TrafficRequest) ([]domain.Counter, error) {
	return s.list(ctx, req)
}

func (s counterStub) Clear(ctx context.Context, scope domain.Scope, c domain.Counter) (int64, bool, error) {
	return s.clear(ctx, scope, c)
}

func TestNamedTrafficReset(t *testing.T) {
	var mu sync.Mutex
	calls := map[domain.Direction]int{}
	s := NewTraffic(counterStub{
		list: func(context.Context, domain.TrafficRequest) ([]domain.Counter, error) {
			t.Fatal("named reset must not discover counters")
			return nil, nil
		},
		clear: func(_ context.Context, scope domain.Scope, c domain.Counter) (int64, bool, error) {
			mu.Lock()
			defer mu.Unlock()
			calls[c.Direction]++
			if scope != domain.User || c.Name != "alice" {
				t.Errorf("unexpected mutation: %v %+v", scope, c)
			}
			// Acknowledged zero is distinct from an absent counter.
			return 0, c.Direction == domain.Uplink, nil
		},
	})
	got, err := s.Get(t.Context(), domain.TrafficRequest{Scope: domain.User, Name: "alice", Reset: true})
	want := []domain.Counter{{Name: "alice", Direction: domain.Uplink}}
	if err != nil || !slices.Equal(got, want) || calls[domain.Uplink] != 1 || calls[domain.Downlink] != 1 {
		t.Fatalf("reset = %+v, %v; exact calls = %v", got, err, calls)
	}
}

func TestGroupTrafficResetUsesOneNativeRequest(t *testing.T) {
	for _, scope := range []domain.Scope{domain.User, domain.Inbound, domain.Outbound} {
		req := domain.TrafficRequest{Scope: scope, Reset: true}
		want := []domain.Counter{
			{Name: "alice", Direction: domain.Uplink, Bytes: 88},
			{Name: "bob", Direction: domain.Downlink},
		}
		calls := 0
		s := NewTraffic(counterStub{
			list: func(ctx context.Context, got domain.TrafficRequest) ([]domain.Counter, error) {
				calls++
				if got != req {
					t.Fatalf("native request = %+v, want %+v", got, req)
				}
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("native reset has no deadline")
				}
				return want, nil
			},
			clear: func(context.Context, domain.Scope, domain.Counter) (int64, bool, error) {
				t.Error("group reset must not clear counters one at a time")
				return 0, false, nil
			},
		})
		got, err := s.Get(t.Context(), req)
		if err != nil || !slices.Equal(got, want) || calls != 1 {
			t.Fatalf("reset = %+v, %v; native calls = %d", got, err, calls)
		}
	}
}

func TestGroupTrafficResetDoesNotRetry(t *testing.T) {
	calls := 0
	s := NewTraffic(counterStub{
		list: func(context.Context, domain.TrafficRequest) ([]domain.Counter, error) {
			calls++
			return nil, context.DeadlineExceeded
		},
		clear: func(context.Context, domain.Scope, domain.Counter) (int64, bool, error) {
			t.Error("group reset must not fall back after an ambiguous error")
			return 0, false, nil
		},
	})
	_, err := s.Get(t.Context(), domain.TrafficRequest{Scope: domain.User, Reset: true})
	if !errors.Is(err, context.DeadlineExceeded) || calls != 1 {
		t.Fatalf("reset error = %v; native calls = %d", err, calls)
	}
}
