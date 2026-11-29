// Package scheduler runs one timer per key at an absolute time.
package scheduler

import (
	"sync"
	"time"
)

// Clock is the time source; Real is the production one.
type Clock interface {
	Now() time.Time
	AfterFunc(d time.Duration, f func()) Timer
}

type Timer interface{ Stop() bool }

type realClock struct{}

func (realClock) Now() time.Time                            { return time.Now() }
func (realClock) AfterFunc(d time.Duration, f func()) Timer { return time.AfterFunc(d, f) }

var Real Clock = realClock{}

type Scheduler struct {
	clock  Clock
	mu     sync.Mutex
	timers map[string]Timer
}

func New(clock Clock) *Scheduler {
	return &Scheduler{clock: clock, timers: map[string]Timer{}}
}

// At runs f at t (at once if t is past), replacing any timer under key.
func (s *Scheduler) At(key string, t time.Time, f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.timers[key]; ok {
		old.Stop()
	}
	var tm Timer
	tm = s.clock.AfterFunc(t.Sub(s.clock.Now()), func() {
		s.mu.Lock()
		if s.timers[key] == tm {
			delete(s.timers, key)
		}
		s.mu.Unlock()
		f()
	})
	s.timers[key] = tm
}

// Cancel stops the timer under key, if any.
func (s *Scheduler) Cancel(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.timers[key]; ok {
		t.Stop()
		delete(s.timers, key)
	}
}

// Len is the number of pending timers.
func (s *Scheduler) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.timers)
}
