package collect

import (
	"context"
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
func Gather(needs []Kind, src Sources, s snapshot.Snapshot) Values {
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
	v.Compaction = CompactionOf(s.Context, src.AutoCompactWindow)
	if !v.Now.IsZero() {
		v.FiveHourWindow = WindowPace(s.FiveHour, FiveHourLength, v.Now, PaceCurve(), Nudge{})
		v.SevenDayWindow = WindowPace(s.SevenDay, SevenDayLength, v.Now, PaceCurve(), Nudge{})
	}
	return v
}

// Pace says how far ahead of time elapsed a usage window's use may run.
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
			// The branch comes from a file and is never late; only
			// whether the tree is dirty is unknown.
			return ReadHead(dir)
		}
	}
}

// gitGrace is how long past the deadline Gather waits for the Git collector to
// hand back what it read before git was stopped.
const gitGrace = 5 * time.Millisecond
