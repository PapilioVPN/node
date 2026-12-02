package services

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/xray/usage/domain"
)

type readerFixture struct {
	read func(context.Context, string, domain.Scope, string) (domain.Usage, error)
}

func (fixture readerFixture) Read(ctx context.Context, id string, scope domain.Scope, name string) (domain.Usage, error) {
	return fixture.read(ctx, id, scope, name)
}

func (fixture readerFixture) List(context.Context, string, domain.Scope) ([]domain.Usage, error) {
	panic("unexpected list")
}

func (readerFixture) Reset(context.Context, domain.Counter) (int64, error) {
	panic("unexpected reset")
}

func (readerFixture) ResetPair(context.Context, domain.CounterPair) (domain.PairReset, error) {
	panic("unexpected pair reset")
}

func (readerFixture) ResetScope(context.Context, domain.ScopeReset, int) ([]domain.CounterReset, error) {
	panic("unexpected scoped reset")
}

func TestGetPreservesCounterPresence(t *testing.T) {
	service := New(readerFixture{read: func(ctx context.Context, id string, scope domain.Scope, name string) (domain.Usage, error) {
		if _, timed := ctx.Deadline(); !timed || id != "primary" || scope != domain.User || name != "team>>>alice" {
			t.Fatalf("read selector = %q %q %q", id, scope, name)
		}
		return domain.Usage{Name: name, HasUplink: true}, nil
	}}, false, 0)
	want := domain.Usage{Name: "team>>>alice", HasUplink: true}
	got, err := service.Get(t.Context(), "primary", domain.User, want.Name)
	if err != nil || got != want {
		t.Fatalf("zero uplink and absent downlink: %+v, %v", got, err)
	}
}

func TestGetRejectsInvalidAndCanceledSelectorsBeforeRead(t *testing.T) {
	service := New(readerFixture{}, false, 0)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := service.Get(ctx, "primary", domain.User, "alice"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read = %v", err)
	}
	if _, err := service.Get(t.Context(), "primary", "unsupported", "alice"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("invalid scope = %v", err)
	}
}

func TestReadLimitReleasesSlotOnError(t *testing.T) {
	var active atomic.Int32
	nativeErr := errors.New("native read failed")
	_, err := withLimit(t.Context(), &active, 4, 2, readTimeout, domain.ErrBusy, func(ctx context.Context) (domain.Usage, error) {
		_, err := withLimit(ctx, &active, 4, 3, readTimeout, domain.ErrBusy, func(context.Context) ([]domain.Usage, error) {
			t.Fatal("busy request entered the native reader")
			return nil, nil
		})
		if !errors.Is(err, domain.ErrBusy) {
			t.Fatalf("nested read = %v, want ErrBusy", err)
		}
		return domain.Usage{}, nativeErr
	})
	if !errors.Is(err, nativeErr) {
		t.Fatalf("first read = %v", err)
	}
	got, err := withLimit(t.Context(), &active, 4, 4, readTimeout, domain.ErrBusy, func(context.Context) ([]domain.Usage, error) {
		return []domain.Usage{{Name: "account"}}, nil
	})
	if err != nil || len(got) != 1 || got[0].Name != "account" {
		t.Fatalf("read after release = %+v, %v", got, err)
	}
}

func TestResetRequiresGrantAndExactSelector(t *testing.T) {
	counter := domain.Counter{ID: "primary", Scope: domain.User, Name: "alice", Direction: domain.Uplink}
	if _, err := New(readerFixture{}, false, 0).Reset(t.Context(), counter); !errors.Is(err, domain.ErrResetDisabled) {
		t.Fatalf("disabled reset = %v", err)
	}
	counter.Direction = ""
	if _, err := New(readerFixture{}, true, 0).Reset(t.Context(), counter); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("missing direction = %v", err)
	}
	counter.Direction = domain.Downlink
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New(readerFixture{}, true, 0).Reset(ctx, counter); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled reset = %v", err)
	}
}
