package collect

import (
	"context"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// Kind names a collected value a segment can declare it needs.
type Kind string

// The collected values.
const (
	// Clock is the current time.
	Clock Kind = "clock"
	// GitRepo is the repository the session works in.
	GitRepo Kind = "git"
)

// Level is how a value stands against its thresholds.
type Level int

// The levels, plainest first.
const (
	Plain Level = iota
	Warn
	Critical
)

// Values is what the renderer collected and derived for one render. Segments
// are handed it and never fetch for themselves (ADR-0013, ADR-0015).
type Values struct {
	// Now is the current time, or zero when the clock was not needed.
	Now time.Time
	// Context is where context used stands.
	Context Level
	// FiveHour is where the five-hour window's pace stands.
	FiveHour Level
	// Git is the repository, or zero when it was not needed, there is none,
	// or it missed the deadline.
	Git Git
	// Compaction is where compaction stands.
	Compaction Compaction
	// FiveHourWindow and SevenDayWindow are where the usage windows stand,
	// zero when the clock was not needed.
	FiveHourWindow, SevenDayWindow WindowState
}

// Sources are where collected values come from, so tests can replace them.
type Sources struct {
	Clock func() time.Time
	Git   func(ctx context.Context, dir string) Git
	// Deadline bounds all collection for one render (ADR-0015).
	Deadline time.Duration
	// AutoCompactWindow is CLAUDE_CODE_AUTO_COMPACT_WINDOW, in tokens; zero
	// when unset.
	AutoCompactWindow int
}

// Gather collects the values the segments that are on need, under one
// deadline, then works out the derived values from them and the normalized
// snapshot. A value that misses the deadline is absent (ADR-0015).
func Gather(needs []Kind, src Sources, s snapshot.Snapshot, ct ContextThresholds, p Pace) Values {
	var v Values
	ctx, cancel := context.WithTimeout(context.Background(), src.Deadline)
	defer cancel()
	for _, k := range needs {
		switch k {
		case Clock:
			v.Now = src.Clock()
		case GitRepo:
			v.Git = gatherGit(ctx, src.Git, s.Dir)
		}
	}
	v.Context = ContextLevel(s.Context, s.ModelKey, ct)
	v.Compaction = CompactionOf(s.Context, src.AutoCompactWindow)
	if !v.Now.IsZero() {
		v.FiveHour = FiveHourLevel(s.FiveHour, v.Now, p)
		v.FiveHourWindow = WindowPace(s.FiveHour, FiveHourLength, v.Now, PaceCurve(), Nudge{})
		v.SevenDayWindow = WindowPace(s.SevenDay, SevenDayLength, v.Now, PaceCurve(), Nudge{})
	}
	return v
}

// ContextThresholds says when context used turns yellow and red. See
// docs/design/segment-groups/context_overview/research.md, What context
// used is for.
type ContextThresholds struct {
	// Warn at this many tokens, where the model's measured quality has
	// fallen by a tenth. Looked up by the model's name, its id normalized:
	// the longest prefix wins, a person's Overrides first, then the model
	// table's Models, then WarnTokensDefault for a model nobody knows
	// (docs/design/research-settings.md, S11).
	Overrides         map[string]int
	Models            map[string]int
	WarnTokensDefault int
	// WrapUpTokens and WrapUpShare: red when fewer than this many tokens, or
	// this share of the window, whichever is larger, remain before compaction.
	WrapUpTokens int
	WrapUpShare  float64
	// CompactBuffer is how far below the auto-compact window compaction
	// fires, in tokens.
	CompactBuffer int
}

// WarnAt is the token count where a model's context turns warn.
func (t ContextThresholds) WarnAt(model string) int {
	n, _ := t.WarnFrom(model)
	return n
}

// Where a model's warn number came from.
const (
	FromOverride = "override"
	FromTable    = "model table"
	FromDefault  = "default"
)

// WarnFrom is WarnAt, and where the number came from: a person's override,
// the model table, or the default.
func (t ContextThresholds) WarnFrom(model string) (int, string) {
	for _, src := range []struct {
		table map[string]int
		from  string
	}{{t.Overrides, FromOverride}, {t.Models, FromTable}} {
		for _, name := range prefixes(model) {
			if n, ok := src.table[name]; ok {
				return n, src.from
			}
		}
	}
	return t.WarnTokensDefault, FromDefault
}

// prefixes are a model's name and each shorter name before a hyphen, longest
// first: claude-opus-6-0, claude-opus-6, claude-opus, claude.
func prefixes(model string) []string {
	var names []string
	for name := model; name != ""; {
		names = append(names, name)
		i := strings.LastIndex(name, "-")
		if i < 0 {
			break
		}
		name = name[:i]
	}
	return names
}

// ContextLevel says whether the session has started to degrade (Warn) or is
// close enough to compaction to wrap up (Critical), for a model by name. The
// auto-compact window is worked out from tokens used and the harness's
// percentage of it.
func ContextLevel(c snapshot.Context, model string, t ContextThresholds) Level {
	if !c.Known || c.UsedPercent <= 0 || c.Tokens <= 0 {
		return Plain
	}
	tokens := float64(c.Tokens)
	window := tokens / (c.UsedPercent / 100)
	compactAt := window - float64(t.CompactBuffer)
	if compactAt-tokens < max(float64(t.WrapUpTokens), t.WrapUpShare*window) {
		return Critical
	}
	if tokens >= float64(t.WarnAt(model)) {
		return Warn
	}
	return Plain
}

// Pace says how far ahead of time elapsed the five-hour window's use may run.
// See docs/design/segment-groups/usage_overview/research.md, v0.1:
// stateless pace.
type Pace struct {
	// The tolerance, in points over pace, is U-shaped across the window:
	// Start at the beginning, falling to Floor at FloorFrom percent elapsed,
	// Floor until FloorUntil, rising to End at the reset.
	Start, Floor, FloorFrom, FloorUntil, End float64
	// Critical is over pace by more than the tolerance, capped at
	// CriticalCap, plus CriticalMargin: the line does not loosen near the end.
	CriticalCap, CriticalMargin float64
}

// fiveHourWindow is the length of the five-hour window.
const fiveHourWindow = 5 * time.Hour

// Tolerance is how many points over pace usage may run at a given share of
// the window elapsed, 0 to 100.
func (p Pace) Tolerance(elapsed float64) float64 {
	switch {
	case elapsed < p.FloorFrom:
		return p.Start - (p.Start-p.Floor)*elapsed/p.FloorFrom
	case elapsed <= p.FloorUntil:
		return p.Floor
	default:
		return p.Floor + (p.End-p.Floor)*(elapsed-p.FloorUntil)/(100-p.FloorUntil)
	}
}

// FiveHourLevel compares used against time elapsed. It keeps no memory
// between updates: stateful pace is planned for v0.5.
func FiveHourLevel(w *snapshot.Window, now time.Time, p Pace) Level {
	if w == nil {
		return Plain
	}
	if w.UsedPercent >= 100 {
		return Critical
	}
	if w.ResetsAt.IsZero() {
		return Plain
	}
	// Multiplied before dividing, in whole durations, so a share that falls
	// exactly on a minute comes out exact.
	gone := fiveHourWindow - w.ResetsAt.Sub(now)
	elapsed := min(max(100*float64(gone)/float64(fiveHourWindow), 0), 100)
	gap := w.UsedPercent - elapsed
	tol := p.Tolerance(elapsed)
	if gap > min(tol, p.CriticalCap)+p.CriticalMargin {
		return Critical
	}
	if gap > tol {
		return Warn
	}
	return Plain
}

// gatherGit runs the Git collector, which honours ctx itself; if it has still
// not returned a moment after the deadline, its value is absent.
func gatherGit(ctx context.Context, read func(context.Context, string) Git, dir string) Git {
	if read == nil || dir == "" {
		return Git{}
	}
	done := make(chan Git, 1)
	go func() { done <- read(ctx, dir) }()
	select {
	case g := <-done:
		return g
	case <-ctx.Done():
		select {
		case g := <-done:
			return g
		case <-time.After(gitGrace):
			return Git{}
		}
	}
}

// gitGrace is how long past the deadline Gather waits for the Git collector to
// hand back what it read before git was stopped.
const gitGrace = 5 * time.Millisecond
