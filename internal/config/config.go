package config

import (
	"errors"
	"path/filepath"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/collect"
)

// Settings is every setting the renderer reads.
type Settings struct {
	// Separator is layout.separator.default: the glyph between segment
	// groups on one line.
	Separator string
	// GaugeCells is how many cells the context gauge has.
	GaugeCells int
	// Context is when context used turns yellow and red.
	Context collect.ContextThresholds
	// Pace is when the five-hour window turns yellow and red.
	Pace collect.Pace
	// StyleReach is style.reach: "value" colors only a segment's value, such
	// as its percent; "segment" colors the whole segment.
	StyleReach string
	// BranchCap is branch.cap: the most columns the branch takes, however
	// wide the terminal.
	BranchCap int
	// Deadline bounds all collection for one render (ADR-0015).
	Deadline time.Duration
}

// Defaults are the built-in settings. Every number is a proposal to revisit
// with real use; see the roadmap's To revisit.
func Defaults() Settings {
	return Settings{
		Separator:  "|",
		GaugeCells: 8,
		StyleReach: "value",
		BranchCap:  50,
		// git status takes about 5 ms in a small repository; 40 ms leaves
		// room under R7's 50 ms for the render itself. Measured 2026-12-17.
		Deadline: 40 * time.Millisecond,
		Context: collect.ContextThresholds{
			// Where Opus 5 and Sonnet 5 first score a tenth below their
			// short-context score on Context Arena's MRCR; other families
			// have no usable data and take Opus's (slim.core v4).
			WarnTokens:      map[string]int{"opus": 128_000, "sonnet": 32_000},
			WarnTokensOther: 128_000,
			WrapUpTokens:    40_000,
			WrapUpShare:     0.1,
			CompactBuffer:   33_000,
		},
		Pace: collect.Pace{
			Start: 15, Floor: 3, FloorFrom: 20, FloorUntil: 50, End: 10,
			CriticalCap: 5, CriticalMargin: 5,
		},
	}
}

// Resolve returns the effective settings, lowest layer to highest
// (ADR-0008). In v0.1 that is the built-in defaults, then environment
// variables; settings files come in v0.3.
func Resolve(getenv func(string) string) Settings {
	s := Defaults()
	if v := getenv("LUMA_HUD_STYLE_REACH"); v == "value" || v == "segment" {
		s.StyleReach = v
	}
	return s
}

// errNoHome means neither XDG_STATE_HOME nor HOME is set.
var errNoHome = errors.New("neither XDG_STATE_HOME nor HOME is set")

// StateDir is where Luma HUD keeps state, such as the last failure:
// $XDG_STATE_HOME/luma/luma-hud, or ~/.local/state/luma/luma-hud (ADR-0008).
func StateDir(getenv func(string) string) (string, error) {
	if dir := getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, "luma", "luma-hud"), nil
	}
	if home := getenv("HOME"); home != "" {
		return filepath.Join(home, ".local", "state", "luma", "luma-hud"), nil
	}
	return "", errNoHome
}
