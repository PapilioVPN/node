package maint

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestStart(t *testing.T) {
	first := Request{ID: strings.Repeat("a", 32), Kind: Xray, Binary: strings.Repeat("b", 64)}
	tests := []struct {
		name string
		req  Request
		want error
	}{
		{name: "same request reuses the record", req: first},
		{name: "same ID cannot change the asset", req: Request{ID: first.ID, Kind: Xray, Binary: strings.Repeat("c", 64)}, want: ErrConflict},
		{name: "other ID waits for the active job", req: Request{ID: strings.Repeat("d", 32), Kind: Xray, Binary: first.Binary}, want: ErrBusy},
		{name: "ID cannot address another path", req: Request{ID: "../outside", Kind: Xray, Binary: first.Binary}, want: ErrInput},
	}
	s := testStore(t)
	if _, err := s.Start(first); err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Start(tt.req)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Start() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		start State
		want  State
		calls int
	}{
		{name: "queued operation executes once", start: Queued, want: Succeeded, calls: 1},
		{name: "interrupted operation is never replayed", start: Running, want: Interrupted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testStore(t)
			request := Request{ID: strings.Repeat("a", 32), Kind: Xray, Binary: strings.Repeat("b", 64)}
			if err := s.write("queue", Operation{Request: request, State: tt.start}); err != nil {
				t.Fatal(err)
			}
			calls := 0
			apply := func(context.Context, Request) (Result, error) {
				calls++
				return Result{CoreVersion: "1.2.3"}, nil
			}
			for range 2 {
				if err := s.run(t.Context(), io.Discard, apply); err != nil {
					t.Fatal(err)
				}
			}
			op, err := s.Start(request)
			if err != nil || op.State != tt.want || calls != tt.calls {
				t.Fatalf("final operation = %+v, calls = %d, error = %v", op, calls, err)
			}
		})
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(dir); err != nil {
		t.Fatal(err)
	}
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return store
}
