package render_test

import (
	"testing"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/legacy/render"
	"github.com/lumaworkshop/luma-hud/internal/legacy/segment"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// line draws slim.core for the standard session with git, at a width.
func line(t *testing.T, g collect.Git, columns int, model, effort string, used float64) string {
	t.Helper()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	s := snapshot.Snapshot{
		Model:    model,
		Effort:   effort,
		Context:  snapshot.Context{Known: true, UsedPercent: used, Tokens: 84_000},
		FiveHour: &snapshot.Window{UsedPercent: used, ResetsAt: now.Add(3 * time.Hour)},
	}
	if used >= 100 {
		s.FiveHour.UsedPercent = 100
	}
	in := segment.Input{Snapshot: s, Values: collect.Values{Now: now, Git: g}}
	got, _, err := render.Draw(render.SlimCore(), render.Segments(8, 50), in, render.Options{Separator: "|", GaugeCells: 8, Reach: render.ReachValue, Columns: columns})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// TestSlimCoreBranchVariants checks each branch variant of slim.core v5, as
// ADR-0011 asks, at the widths the mockup shows.
func TestSlimCoreBranchVariants(t *testing.T) {
	t.Parallel()
	main := collect.Git{Known: true, Branch: "main", Dirty: collect.Clean}
	long := "feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals"
	tests := []struct {
		name    string
		g       collect.Git
		columns int
		want    string
	}{
		{"standard look", main, 80, "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | main"},
		{"uncommitted changes", collect.Git{Known: true, Branch: "main", Dirty: collect.Dirty}, 80, "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | main*"},
		{"git too slow for the *", collect.Git{Known: true, Branch: "main"}, 80, "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | main?"},
		{"cut in the middle at 80", collect.Git{Known: true, Branch: "claude/fix-render-deadline-a1b2c3d4e5", Dirty: collect.Clean}, 80,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | claude/fix-render…eadline-a1b2c3d4e5"},
		{"a ticket key at 80", collect.Git{Known: true, Branch: long, Dirty: collect.Clean}, 80,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | feature/LUMA-1234…o-narrow-terminals"},
		{"at 120, capped at 50", collect.Git{Known: true, Branch: long, Dirty: collect.Clean}, 120,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | feature/LUMA-1234-make-t…adapt-to-narrow-terminals"},
		{"at 60, the key kept", collect.Git{Known: true, Branch: long, Dirty: collect.Clean}, 60,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | …LUMA-1234…inals"},
		{"detached at a tag", collect.Git{Known: true, Detached: true, Commit: "a1b2c3d", Tag: "v0.1.5", Dirty: collect.Clean}, 80,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | v0.1.5 (detached)"},
		{"detached at a commit", collect.Git{Known: true, Detached: true, Commit: "a1b2c3d", Dirty: collect.Clean}, 80,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | a1b2c3d (detached)"},
		{"detached, short of room", collect.Git{Known: true, Detached: true, Commit: "a1b2c3d", Tag: "v0.1.5", Dirty: collect.Clean}, 55,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | v0.1.5"},
		{"below 8 columns of room", main, 50, "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42%"},
		{"outside a repository", collect.Git{}, 80, "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42%"},
		{"no width given", collect.Git{Known: true, Branch: long, Dirty: collect.Clean}, 0,
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 42% | feature/LUMA-1234-make-t…adapt-to-narrow-terminals"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := line(t, tt.g, tt.columns, "Opus 4.5", "high", 42); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestLongestLikelyFits checks the mockup's longest line fills an 80-column
// terminal exactly: 76 columns, the four the harness keeps left over.
func TestLongestLikelyFits(t *testing.T) {
	t.Parallel()
	g := collect.Git{Known: true, Branch: "feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", Dirty: collect.Dirty}
	got := line(t, g, 80, "Sonnet 4.5", "medium", 100)
	want := "Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ 100% | 5h 100% | feature/LUMA-1234…w-terminals*"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if n := len([]rune(want)); n != 76 {
		t.Errorf("the mockup's longest line is %d columns, want 76", n)
	}
}
