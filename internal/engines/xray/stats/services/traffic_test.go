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

func TestTrafficReset(t *testing.T) {
	for _, name := range []string{"alice", ""} {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var discovery int
			calls := map[domain.Direction]int{}
			s := NewTraffic(counterStub{
				list: func(_ context.Context, r domain.TrafficRequest) ([]domain.Counter, error) {
					discovery++
					if r.Reset || r.Scope != domain.User {
						t.Fatalf("unsafe discovery: %+v", r)
					}
					return []domain.Counter{{Name: "alice", Direction: domain.Uplink, Bytes: 88}, {Name: "alice", Direction: domain.Downlink, Bytes: 99}}, nil
				},
				clear: func(_ context.Context, scope domain.Scope, c domain.Counter) (int64, bool, error) {
					mu.Lock()
					defer mu.Unlock()
					calls[c.Direction]++
					if scope != domain.User || c.Name != "alice" {
						t.Errorf("unexpected mutation: %v %+v", scope, c)
					}
					// An acknowledged zero remains present. A missing counter
					// is not present even though its scalar zero matches it.
					return 0, c.Direction == domain.Uplink, nil
				},
			})
			got, err := s.Get(t.Context(), domain.TrafficRequest{Scope: domain.User, Name: name, Reset: true})
			if err != nil || len(got) != 1 || got[0] != (domain.Counter{Name: "alice", Direction: domain.Uplink}) {
				t.Fatalf("reset = %+v, %v", got, err)
			}
			if (name == "" && discovery != 1) || (name != "" && discovery != 0) || calls[domain.Uplink] != 1 || calls[domain.Downlink] != 1 {
				t.Fatalf("discovery = %d, exact calls = %v", discovery, calls)
			}
		})
	}
}

func TestTrafficResetPreflight(t *testing.T) {
	sample := domain.Counter{Name: "alice", Direction: domain.Uplink}
	for _, tt := range []struct {
		name    string
		targets []domain.Counter
		want    error
	}{
		{"duplicate", []domain.Counter{sample, sample}, domain.ErrResetTargets},
		{"oversize", make([]domain.Counter, resetLimit+1), domain.ErrResetLimit},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := NewTraffic(counterStub{
				list: func(context.Context, domain.TrafficRequest) ([]domain.Counter, error) { return tt.targets, nil },
				clear: func(context.Context, domain.Scope, domain.Counter) (int64, bool, error) {
					t.Error("mutation before successful preflight")
					return 0, false, nil
				},
			})
			if _, err := s.Get(t.Context(), domain.TrafficRequest{Scope: domain.User, Reset: true}); !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestGroupResetOnlyClearsObservedNonzeroCounters(t *testing.T) {
	idle := domain.Counter{Name: "alice", Direction: domain.Uplink}
	active := domain.Counter{Name: "bob", Direction: domain.Downlink, Bytes: 88}
	wrapped := domain.Counter{Name: "charlie", Direction: domain.Uplink, Bytes: -1}
	for _, tt := range []struct {
		name      string
		discovery []domain.Counter
		want      []domain.Counter
		writes    int
	}{
		{name: "all zero", discovery: []domain.Counter{idle}, want: []domain.Counter{idle}},
		{name: "mixed", discovery: []domain.Counter{idle, active, wrapped}, want: []domain.Counter{
			idle,
			{Name: "bob", Direction: domain.Downlink, Bytes: 123},
			{Name: "charlie", Direction: domain.Uplink, Bytes: -9},
		}, writes: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			var reads, writes int
			// Alice's counter gained traffic after the snapshot. Its zero
			// observation is the point at which the no-op reset takes effect.
			aliceBytes := int64(7)
			s := NewTraffic(counterStub{
				list: func(_ context.Context, req domain.TrafficRequest) ([]domain.Counter, error) {
					reads++
					if req.Reset || req.Scope != domain.User {
						t.Fatalf("unsafe discovery: %+v", req)
					}
					return append([]domain.Counter(nil), tt.discovery...), nil
				},
				clear: func(_ context.Context, scope domain.Scope, c domain.Counter) (int64, bool, error) {
					mu.Lock()
					defer mu.Unlock()
					writes++
					if scope != domain.User {
						t.Errorf("unexpected scope: %v", scope)
					}
					switch c.Name {
					case "bob":
						return 123, true, nil
					case "charlie":
						return -9, true, nil
					default:
						before := aliceBytes
						aliceBytes = 0
						return before, true, nil
					}
				},
			})
			got, err := s.Get(t.Context(), domain.TrafficRequest{Scope: domain.User, Reset: true})
			if err != nil || !slices.Equal(got, tt.want) || reads != 1 || writes != tt.writes || aliceBytes != 7 {
				t.Fatalf("reset = %+v, %v; reads=%d writes=%d later bytes=%d; want %+v, one read and %d writes", got, err, reads, writes, aliceBytes, tt.want, tt.writes)
			}
		})
	}
}
