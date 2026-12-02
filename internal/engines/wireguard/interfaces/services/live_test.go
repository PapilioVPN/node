package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
)

type failedUpdateControl struct {
	Control
	link      domain.Interface
	updateErr error
	updates   int
	removed   bool
}

func (c *failedUpdateControl) Create(_ context.Context, owner domain.Link, cfg domain.Config) (domain.Interface, error) {
	c.link = domain.Interface{Name: owner.Name, Index: 2, Alias: owner.Alias, Up: true, MTU: cfg.MTU}
	return c.link, nil
}

func (c *failedUpdateControl) UpdateMTU(_ context.Context, _ domain.Link, _, _ uint32) (domain.Interface, error) {
	c.updates++
	return domain.Interface{}, c.updateErr
}

func (c *failedUpdateControl) Remove(_ context.Context, owner domain.Link) error {
	if owner.Index != c.link.Index || owner.Alias != c.link.Alias {
		return domain.ErrConflict
	}
	c.removed = true
	return nil
}

func TestLiveMTUFailure(t *testing.T) {
	for _, tc := range []struct {
		name          string
		updateErr     error
		keepConfirmed bool
	}{
		{"confirmed previous MTU", domain.ErrUnavailable, true},
		{"unknown outcome", domain.ErrUnconfirmed, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			control := &failedUpdateControl{updateErr: tc.updateErr}
			service := New("wg0", control, nil, nil)
			initial, err := service.Start(t.Context(), "wg0", []byte(validSource))
			if err != nil {
				t.Fatal(err)
			}
			proposed := []byte(strings.TrimSuffix(validSource, "}") + `,"mtu":1380}`)
			if _, err := service.Start(t.Context(), "wg0", proposed); !errors.Is(err, tc.updateErr) {
				t.Fatalf("Start returned %v, want %v", err, tc.updateErr)
			}
			want := ""
			if tc.keepConfirmed {
				want = initial.AppliedSHA256
			}
			if got := service.AppliedHash(control.link); got != want {
				t.Fatalf("applied hash = %q, want %q", got, want)
			}
			if !tc.keepConfirmed {
				if _, err := service.Start(t.Context(), "wg0", proposed); !errors.Is(err, domain.ErrConflict) || control.updates != 1 {
					t.Fatalf("another update after an unknown outcome = %v, native calls = %d", err, control.updates)
				}
			}
			if err := service.Stop(t.Context(), "wg0"); err != nil || !control.removed {
				t.Fatalf("Stop failed to clean up the owned interface: %v", err)
			}
		})
	}
}
