package collect

import (
	"time"

	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// The usage windows' lengths.
const (
	FiveHourLength = 5 * time.Hour
	SevenDayLength = 7 * 24 * time.Hour
)

// PaceCurve is the pace curve, fixed in code for the MVP: a tolerance of 15
// points at the start of a window, 3 from 20% to 50% elapsed, 10 at the
// reset; critical 5 points past it, the tolerance capped at 5. The same for
// both windows, scaled to each (docs/design/segment-groups/usage_overview/
// design.md, Conditions).
func PaceCurve() Pace {
	return Pace{Start: 15, Floor: 3, FloorFrom: 20, FloorUntil: 50, End: 10, CriticalCap: 5, CriticalMargin: 5}
}

// Nudge moves the pace curve's warn and critical lines, in points; zero for
// the MVP, so a knob to tune them after it is only a settings row.
type Nudge struct {
	Warn, Critical float64
}

// WindowState is where a usage window stands for one render.
type WindowState struct {
	// Known is false when the harness sent no such window.
	Known bool
	// Level is plain, warn when off pace, or critical when it won't make it.
	Level Level
	// OffPace and WontMakeIt are the two conditions apart: early in a window,
	// where the tolerance is loose, it can be past critical's line and not
	// warn's.
	OffPace, WontMakeIt bool
	// ResetKnown is true when the harness sent the reset time; ToReset and
	// SinceReset are then the time left before the next reset and gone since
	// the last.
	ResetKnown          bool
	ToReset, SinceReset time.Duration
}

// WindowPace compares a window's use against its time elapsed, as a share
// of length. It keeps no memory between updates.
func WindowPace(w *snapshot.Window, length time.Duration, now time.Time, p Pace, n Nudge) WindowState {
	if w == nil {
		return WindowState{}
	}
	st := WindowState{Known: true}
	if !w.ResetsAt.IsZero() {
		st.ResetKnown = true
		st.ToReset = min(max(w.ResetsAt.Sub(now), 0), length)
		st.SinceReset = length - st.ToReset
	}
	if st.ResetKnown {
		// Multiplied before dividing, in whole durations, so a share that
		// falls exactly on a minute comes out exact.
		elapsed := 100 * float64(st.SinceReset) / float64(length)
		gap := w.UsedPercent - elapsed
		tol := p.Tolerance(elapsed)
		st.WontMakeIt = gap > min(tol, p.CriticalCap)+p.CriticalMargin+n.Critical
		st.OffPace = gap > tol+n.Warn
	}
	if w.UsedPercent >= 100 {
		st.WontMakeIt = true
	}
	switch {
	case st.WontMakeIt:
		st.Level = Critical
	case st.OffPace:
		st.Level = Warn
	}
	return st
}
