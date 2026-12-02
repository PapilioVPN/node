package infra

import (
	"sync"
	"testing"
	"time"
)

func TestLastSeen(t *testing.T) {
	tracker := NewLastSeen()
	if !(*LastSeen)(nil).Latest().IsZero() || !tracker.Latest().IsZero() {
		t.Fatal("an unobserved tracker must return zero")
	}
	tracker.Mark()
	first := tracker.Latest()
	if first.IsZero() {
		t.Fatal("first observation was not recorded")
	}
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(tracker.Mark)
	}
	workers.Wait()
	if latest := tracker.Latest(); latest.Before(first) || latest.After(time.Now()) {
		t.Fatalf("latest observation %v is outside the expected interval", latest)
	}
}
