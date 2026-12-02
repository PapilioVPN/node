package services

import (
	"context"
	"errors"
	"testing"

	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"github.com/PapilioVPN/node/internal/engines/wireguard/stats/domain"
)

type linkReaderFunc func(context.Context, string) (domain.LinkTrafficSample, error)

func (read linkReaderFunc) ReadInterfaceTraffic(ctx context.Context, name string) (domain.LinkTrafficSample, error) {
	return read(ctx, name)
}

func TestInterfaceUsageBaseline(t *testing.T) {
	const name = "wg-test"
	sample := domain.LinkTrafficSample{Counters: domain.Counters{RXBytes: 100, TXBytes: 300}, Index: 1, Alias: "test-link"}
	service := NewTraffic(name, linkReaderFunc(func(context.Context, string) (domain.LinkTrafficSample, error) {
		return sample, nil
	}), nil, true)
	read := func(want domain.Counters) {
		t.Helper()
		if got, err := service.GetInterfaceUsage(t.Context(), name); err != nil || got != want {
			t.Fatalf("usage = %+v, %v, want %+v", got, err, want)
		}
	}
	read(domain.Counters{})
	sample.Counters = domain.Counters{RXBytes: 125, TXBytes: 360}
	want := domain.Counters{RXBytes: 25, TXBytes: 60}
	read(want)
	read(want)
	if got, err := service.ResetInterfaceUsage(t.Context(), name); err != nil || got != want {
		t.Fatalf("reset = %+v, %v, want %+v", got, err, want)
	}
	read(domain.Counters{})
	sample.Counters = domain.Counters{RXBytes: 400, TXBytes: 500}
	sample.Index++
	read(domain.Counters{})
	sample.TXBytes--
	read(domain.Counters{})
	sample.RXBytes += 19
	read(domain.Counters{RXBytes: 19})
}

func TestInterfaceUsageRejectsRemovedLinkSample(t *testing.T) {
	const name = "wg-test"
	var service *Traffic
	service = NewTraffic(name, linkReaderFunc(func(context.Context, string) (domain.LinkTrafficSample, error) {
		service.ForgetLinkTraffic()
		return domain.LinkTrafficSample{Index: 1}, nil
	}), nil, true)
	if _, err := service.ResetInterfaceUsage(t.Context(), name); !errors.Is(err, interfacesdomain.ErrBusy) {
		t.Fatalf("removed link reset returned %v", err)
	}
	if service.linkBase.Index != 0 {
		t.Fatal("removed link reset changed the baseline")
	}
}

func TestInterfaceUsageResetRequiresManagedMode(t *testing.T) {
	service := NewTraffic("wg-test", nil, nil, false)
	if _, err := service.ResetInterfaceUsage(t.Context(), "wg-test"); !errors.Is(err, domain.ErrLinkResetDisabled) {
		t.Fatalf("read-only reset returned %v", err)
	}
}
