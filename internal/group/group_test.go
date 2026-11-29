package group

import (
	"testing"
	"time"
)

func TestValidName(t *testing.T) {
	for name, ok := range map[string]bool{
		"  raid  ": true, "x": false, "@here": false, "Everyone": false,
		"a:b": false, "abcdefghijklmnopqrstuvwxyz0123456": false, "ok": true,
	} {
		if _, err := ValidName(name); (err == nil) != ok {
			t.Errorf("ValidName(%q) err=%v, want ok=%v", name, err, ok)
		}
	}
}

func TestEndsAt(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		choice, custom string
		want           time.Duration
		ok             bool
	}{
		{"1h", "", time.Hour, true},
		{"24h", "", 24 * time.Hour, true},
		{"custom", "90m", 90 * time.Minute, true},
		{"custom", "10m", 0, false},
		{"custom", "73h", 0, false},
		{"custom", "soon", 0, false},
		{"5h", "", 0, false},
	}
	for _, c := range cases {
		got, err := EndsAt(c.choice, c.custom, now)
		if (err == nil) != c.ok || (c.ok && got.Sub(now) != c.want) {
			t.Errorf("EndsAt(%q, %q) = %v, %v", c.choice, c.custom, got.Sub(now), err)
		}
	}
}

func TestTonight(t *testing.T) {
	ny := tonight
	cases := []struct{ now, want time.Time }{
		{time.Date(2026, 6, 1, 20, 0, 0, 0, ny), time.Date(2026, 6, 2, 2, 0, 0, 0, ny)},
		{time.Date(2026, 6, 2, 1, 0, 0, 0, ny), time.Date(2026, 6, 2, 2, 0, 0, 0, ny)},
		{time.Date(2026, 6, 2, 2, 0, 0, 0, ny), time.Date(2026, 6, 3, 2, 0, 0, 0, ny)},
	}
	for _, c := range cases {
		if got := Tonight(c.now); !got.Equal(c.want) {
			t.Errorf("Tonight(%v) = %v, want %v", c.now, got, c.want)
		}
	}
	// Spring forward 2026-03-08: 02:00 does not exist.
	got := Tonight(time.Date(2026, 3, 7, 22, 0, 0, 0, ny))
	if h := got.In(ny).Hour(); h != 3 {
		t.Errorf("spring-forward Tonight hour = %d, want 3", h)
	}
	// Fall back 2026-11-01: 02:00 EST, after the second 01:00.
	got = Tonight(time.Date(2026, 10, 31, 22, 0, 0, 0, ny))
	if want := time.Date(2026, 11, 1, 7, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("fall-back Tonight = %v, want %v", got, want)
	}
}

func TestMembership(t *testing.T) {
	g := Group{Slots: 1}
	if err := g.Join(1); err != nil {
		t.Fatal(err)
	}
	if err := g.Join(1); err != ErrMember {
		t.Errorf("rejoin: %v", err)
	}
	if err := g.Join(2); err != ErrFull {
		t.Errorf("full: %v", err)
	}
	if err := g.Leave(2); err != ErrNotIn {
		t.Errorf("leave stranger: %v", err)
	}
	if err := g.Leave(1); err != nil || len(g.Members) != 0 {
		t.Errorf("leave: %v %v", err, g.Members)
	}
}

func TestRemind(t *testing.T) {
	var g Group
	g.Remind(1, time.Hour)
	g.Remind(1, 15*time.Minute)
	if len(g.Reminders) != 1 || g.Reminders[0].Lead != 15*time.Minute {
		t.Fatalf("replace: %v", g.Reminders)
	}
	g.Remind(1, 0)
	if len(g.Reminders) != 0 {
		t.Fatalf("clear: %v", g.Reminders)
	}
}
