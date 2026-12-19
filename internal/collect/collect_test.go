package collect_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// timeline runs a five-hour window minute by minute, with a burn rate per
// minute in tenths of pace, and returns each change of level, as in
// docs/design/segment-groups/usage_overview/research.md, v0.1: stateless
// pace. Usage is worked out from a whole-number sum, so it is exact where a
// line falls exactly on a minute.
func timeline(rate func(minute int) int) string {
	p := config.Defaults().Pace
	reset := time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC)
	start := reset.Add(-5 * time.Hour)
	tenths := 0
	prev := collect.Plain
	var events []string
	names := map[collect.Level]string{collect.Plain: "plain", collect.Warn: "yellow", collect.Critical: "red"}
	for m := range 300 {
		tenths += rate(m)
		used := float64(tenths) / 30 // tenths of pace-minutes, as percent of 300 minutes
		now := start.Add(time.Duration(m+1) * time.Minute)
		l := collect.FiveHourLevel(&snapshot.Window{UsedPercent: used, ResetsAt: reset}, now, p)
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

func TestFiveHourPaceTimeline(t *testing.T) {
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
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := timeline(tt.rate); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

// TestContextLevelByWindow checks the points that matter by model and
// window size, from docs/design/segment-groups/context_overview/research.md.
func TestContextLevelByWindow(t *testing.T) {
	t.Parallel()
	th := config.Defaults().Context
	tests := []struct {
		name   string
		model  string
		window float64 // the auto-compact window, in tokens
		tokens int
		want   collect.Level
	}{
		{"opus 400K, typical start", "claude-opus-5-5", 400_000, 20_000, collect.Plain},
		{"opus 400K, just under yellow", "claude-opus-5-5", 400_000, 127_999, collect.Plain},
		{"opus 400K, yellow", "claude-opus-5-5", 400_000, 128_000, collect.Warn},
		{"opus 400K, red", "claude-opus-5-5", 400_000, 330_000, collect.Critical},
		{"opus 1M, yellow at 13%", "claude-opus-5-5", 1_000_000, 128_000, collect.Warn},
		{"opus 1M, red", "claude-opus-5-5", 1_000_000, 870_000, collect.Critical},
		{"opus 200K, red comes before yellow", "claude-opus-5-5", 200_000, 127_500, collect.Critical},
		{"sonnet 400K, just under yellow", "claude-sonnet-4-5", 400_000, 31_999, collect.Plain},
		{"sonnet 400K, yellow", "claude-sonnet-4-5", 400_000, 32_000, collect.Warn},
		{"sonnet 400K, red", "claude-sonnet-4-5", 400_000, 330_000, collect.Critical},
		{"haiku takes the default", "claude-haiku-4-5", 400_000, 127_999, collect.Plain},
		{"fable takes the default", "claude-fable-5", 400_000, 128_000, collect.Warn},
		{"no id takes the default", "", 400_000, 128_000, collect.Warn},
	}
	for _, tt := range tests {
		c := snapshot.Context{Known: true, Tokens: tt.tokens, UsedPercent: float64(tt.tokens) / tt.window * 100}
		if got := collect.ContextLevel(c, tt.model, th); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestContextLevelUnknownIsPlain(t *testing.T) {
	t.Parallel()
	if got := collect.ContextLevel(snapshot.Context{}, "claude-opus-5-5", config.Defaults().Context); got != collect.Plain {
		t.Errorf("got %v", got)
	}
}
