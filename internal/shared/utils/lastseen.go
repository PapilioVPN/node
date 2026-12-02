// Package utils contains reusable helpers without external I/O.
package utils

import (
	"sync/atomic"
	"time"
)

type LastSeen struct {
	start time.Time
	last  atomic.Int64
}

func NewLastSeen() *LastSeen { return &LastSeen{start: time.Now()} }

func (tracker *LastSeen) Mark() {
	mark := time.Since(tracker.start).Nanoseconds()
	for last := tracker.last.Load(); mark > last; last = tracker.last.Load() {
		if tracker.last.CompareAndSwap(last, mark) {
			return
		}
	}
}

// Latest returns zero when tracking is disabled or no observation was recorded.
func (tracker *LastSeen) Latest() time.Time {
	if tracker != nil {
		if last := tracker.last.Load(); last != 0 {
			return tracker.start.Add(time.Duration(last))
		}
	}
	return time.Time{}
}
