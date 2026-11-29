package scheduler

import (
	"testing"
	"time"
)

type fakeTimer struct {
	f       func()
	stopped bool
	at      time.Duration
}

func (t *fakeTimer) Stop() bool { t.stopped = true; return true }

type fakeClock struct {
	now    time.Time
	timers []*fakeTimer
}

func (c *fakeClock) Now() time.Time { return c.now }
func (c *fakeClock) AfterFunc(d time.Duration, f func()) Timer {
	t := &fakeTimer{f: f, at: d}
	c.timers = append(c.timers, t)
	return t
}

func TestAtReplacesAndCancels(t *testing.T) {
	c := &fakeClock{now: time.Unix(1000, 0)}
	s := New(c)
	fired := 0
	s.At("a", c.now.Add(time.Minute), func() { fired++ })
	s.At("a", c.now.Add(time.Hour), func() { fired += 10 })
	if !c.timers[0].stopped || c.timers[1].at != time.Hour || s.Len() != 1 {
		t.Fatal("At did not replace the timer")
	}
	c.timers[1].f()
	if fired != 10 || s.Len() != 0 {
		t.Fatalf("fired=%d len=%d", fired, s.Len())
	}
	s.At("b", c.now, func() {})
	s.Cancel("b")
	if !c.timers[2].stopped || s.Len() != 0 {
		t.Fatal("Cancel did not stop")
	}
}

func TestStaleTimerKeepsReplacement(t *testing.T) {
	c := &fakeClock{now: time.Unix(0, 0)}
	s := New(c)
	s.At("a", c.now, func() {})
	s.At("a", c.now, func() {})
	c.timers[0].f() // fired despite Stop: must not drop the new one
	if s.Len() != 1 {
		t.Fatal("stale timer removed its replacement")
	}
}
