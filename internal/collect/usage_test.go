package collect_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// windowTimeline runs a window of any length in 300 steps, with a burn rate
// per step in tenths of pace, and returns each change of level, step by
// step, as timeline does for the five-hour window.
func windowTimeline(length time.Duration, n collect.Nudge, rate func(step int) int) string {
	reset := time.Date(2026, 1, 8, 17, 0, 0, 0, time.UTC)
	start := reset.Add(-length)
	step := length / 300
	tenths := 0
	prev := collect.Plain
	var events []string
	names := map[collect.Level]string{collect.Plain: "plain", collect.Warn: "yellow", collect.Critical: "red"}
	for m := range 300 {
		tenths += rate(m)
		used := float64(tenths) / 30
		now := start.Add(time.Duration(m+1) * step)
		l := collect.WindowPace(&snapshot.Window{UsedPercent: used, ResetsAt: reset}, length, now, collect.PaceCurve(), n).Level
		if l != prev {
			events = append(events, fmt.Sprintf("%s at %d", names[l], m+1))
			prev = l
		}
	}
	if len(events) == 0 {
		return "plain throughout"
	}
	return strings.Join(events, ", ")
}

// TestWindowPace checks the pace curve over the five-hour window, as
// v0.3's, and over the seven-day window, the same curve scaled to the week.
func TestWindowPace(t *testing.T) {
	t.Parallel()
	steady := func(tenths int) func(int) int { return func(int) int { return tenths } }
	tests := []struct {
		name string
		rate func(int) int
		want string
	}{
		{"0.8x steady", steady(8), "plain throughout"},
		{"1.0x steady, out exactly at the reset", steady(10), "red at 300"},
		{"1.2x steady", steady(12), "yellow at 57, red at 121"},
		{"2x steady", steady(20), "yellow at 29, red at 31"},
		{"hot start, slows", func(m int) int {
			if m < 90 {
				return 18
			}
			return 6
		}, "yellow at 33, red at 38, yellow at 195, plain at 223"},
	}
	for _, tt := range tests {
		for _, length := range []time.Duration{collect.FiveHourLength, collect.SevenDayLength} {
			t.Run(fmt.Sprintf("%s over %v", tt.name, length), func(t *testing.T) {
				t.Parallel()
				if got := windowTimeline(length, collect.Nudge{}, tt.rate); got != tt.want {
					t.Errorf("got  %s\nwant %s", got, tt.want)
				}
				if got, legacy := windowTimeline(length, collect.Nudge{}, tt.rate), timeline(tt.rate); length == collect.FiveHourLength && got != legacy {
					t.Errorf("differs from v0.3: %s, v0.3 %s", got, legacy)
				}
			})
		}
	}
}

// TestNudge checks the nudge moves each line apart: a later warn, then a
// later critical.
func TestNudge(t *testing.T) {
	t.Parallel()
	steady := func(int) int { return 12 }
	tests := []struct {
		n    collect.Nudge
		want string
	}{
		{collect.Nudge{}, "yellow at 57, red at 121"},
		{collect.Nudge{Warn: 3}, "yellow at 91, red at 121"},
		{collect.Nudge{Critical: 3}, "yellow at 57, red at 196"},
	}
	for _, tt := range tests {
		if got := windowTimeline(collect.FiveHourLength, tt.n, steady); got != tt.want {
			t.Errorf("%+v: got %s, want %s", tt.n, got, tt.want)
		}
	}
}

func TestWindowReset(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		w    *snapshot.Window
		want collect.WindowState
	}{
		{"no window", nil, collect.WindowState{}},
		{"no reset time", &snapshot.Window{UsedPercent: 37}, collect.WindowState{Known: true}},
		{"no reset time, used up", &snapshot.Window{UsedPercent: 100}, collect.WindowState{Known: true, Level: collect.Critical, WontMakeIt: true}},
		{"8 minutes before the reset", &snapshot.Window{UsedPercent: 37, ResetsAt: now.Add(8 * time.Minute)},
			collect.WindowState{Known: true, ResetKnown: true, ToReset: 8 * time.Minute, SinceReset: 4*time.Hour + 52*time.Minute}},
		{"3 minutes after the reset", &snapshot.Window{UsedPercent: 1, ResetsAt: now.Add(4*time.Hour + 57*time.Minute)},
			collect.WindowState{Known: true, ResetKnown: true, ToReset: 4*time.Hour + 57*time.Minute, SinceReset: 3 * time.Minute}},
		{"a reset time already past", &snapshot.Window{UsedPercent: 37, ResetsAt: now.Add(-time.Minute)},
			collect.WindowState{Known: true, ResetKnown: true, ToReset: 0, SinceReset: 5 * time.Hour, Level: collect.Plain}},
	}
	for _, tt := range tests {
		if got := collect.WindowPace(tt.w, collect.FiveHourLength, now, collect.PaceCurve(), collect.Nudge{}); got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

// TestBothConditions checks the two conditions apart: early in a window,
// past critical's line but inside warn's loose tolerance.
func TestBothConditions(t *testing.T) {
	t.Parallel()
	reset := time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC)
	at := func(elapsed float64) time.Time {
		return reset.Add(-collect.FiveHourLength + time.Duration(elapsed/100*float64(collect.FiveHourLength)))
	}
	tests := []struct {
		name              string
		used, elapsed     float64
		offPace, wontMake bool
	}{
		{"on pace", 37, 40, false, false},
		{"off pace", 52, 46, true, false},
		{"won't make it", 61, 40, true, true},
		{"early: past critical, inside warn", 13, 1, false, true},
	}
	for _, tt := range tests {
		st := collect.WindowPace(&snapshot.Window{UsedPercent: tt.used, ResetsAt: reset}, collect.FiveHourLength, at(tt.elapsed), collect.PaceCurve(), collect.Nudge{})
		if st.OffPace != tt.offPace || st.WontMakeIt != tt.wontMake {
			t.Errorf("%s: %+v", tt.name, st)
		}
	}
}
