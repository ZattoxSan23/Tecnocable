package audience

import (
	"testing"
	"time"
)

func TestCreditRequiresContinuousForegroundPlaying(t *testing.T) {
	start := time.Date(2026, 9, 26, 20, 0, 0, 0, time.UTC)
	cases := []struct {
		name          string
		before, after State
		foreground    bool
		mono          int64
		server        time.Duration
		want          time.Duration
	}{
		{"playing", Playing, Playing, true, 30000, 30 * time.Second, 30 * time.Second},
		{"paused", Paused, Playing, true, 30000, 30 * time.Second, 0},
		{"buffering", Buffering, Playing, true, 30000, 30 * time.Second, 0},
		{"background", Playing, Playing, false, 30000, 30 * time.Second, 0},
		{"server cap", Playing, Playing, true, 90000, 20 * time.Second, 20 * time.Second},
		{"expired presence", Playing, Playing, true, 120000, 120 * time.Second, 0},
		{"seek cannot credit", Playing, Playing, true, 0, 30 * time.Second, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CreditInterval(start, start.Add(tc.server), 0, tc.mono, tc.before, tc.after, tc.foreground)
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestUnionCreditDoesNotDoubleTwoDevices(t *testing.T) {
	start := time.Date(2026, 9, 26, 20, 0, 0, 0, time.UTC)
	a := UnionCredit(start, start.Add(30*time.Second), start)
	b := UnionCredit(start.Add(10*time.Second), start.Add(40*time.Second), a.End)
	if a.Credit != 30*time.Second || b.Credit != 10*time.Second {
		t.Fatalf("a=%v b=%v", a, b)
	}
}

func TestSplitHour(t *testing.T) {
	start := time.Date(2026, 9, 27, 0, 59, 50, 0, time.UTC)
	pieces := SplitHours(start, start.Add(20*time.Second))
	if len(pieces) != 2 || pieces[0].Duration() != 10*time.Second || pieces[1].Duration() != 10*time.Second {
		t.Fatalf("%v", pieces)
	}
}
