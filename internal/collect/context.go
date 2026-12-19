package collect

import (
	"math"

	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// Compaction is where compaction stands for one render.
type Compaction struct {
	// Known is false while context used is unknown.
	Known bool
	// Window is the auto-compact window, in tokens.
	Window int
	// Left is how many tokens are left before compaction runs, a buffer
	// below the window; below zero once past it.
	Left int
}

// CompactBuffer is how far below the auto-compact window compaction runs,
// about 33K on the 400K default (docs/design/segment-groups/
// context_overview/research.md).
const CompactBuffer = 33_000

// likelyWindows are the auto-compact windows most sessions have: Claude
// Code's 400K default on 1M models, and the common full windows.
func likelyWindows() []int { return []int{200_000, 400_000, 1_000_000} }

// CompactionOf works out the auto-compact window, which the harness does
// not send, as tokens used over their share of it. The share comes rounded
// to a whole number, so the window is taken as a likely size when one lies
// within what the rounding allows: the model's full window, a likely
// window no larger, or set, the window from CLAUDE_CODE_AUTO_COMPACT_WINDOW;
// otherwise the figure worked out. To revisit after the MVP for a way that
// needs no guess (docs/design/mvp-roadmap.md, To revisit).
func CompactionOf(c snapshot.Context, set int) Compaction {
	if !c.Known || c.UsedPercent <= 0 || c.Tokens <= 0 {
		return Compaction{}
	}
	tokens := float64(c.Tokens)
	worked := tokens * 100 / c.UsedPercent
	// How far the share may be from the truth: half a point, as rounded to
	// a whole number, or as near the edge with decimals.
	const slack = 0.5
	low := tokens * 100 / (c.UsedPercent + slack)
	high := math.Inf(1)
	if c.UsedPercent > slack {
		high = tokens * 100 / (c.UsedPercent - slack)
	}
	// In order of likelihood, so the first wins a tie: the window set, then
	// Claude Code's 400K default on a larger model, then the model's own.
	candidates := []int{set}
	if c.WindowSize >= 400_000 {
		candidates = append(candidates, 400_000)
	}
	candidates = append(candidates, c.WindowSize)
	for _, w := range likelyWindows() {
		if c.WindowSize <= 0 || w <= c.WindowSize {
			candidates = append(candidates, w)
		}
	}
	window := int(math.Round(worked))
	best := math.Inf(1)
	for _, w := range candidates {
		f := float64(w)
		if w <= 0 || f < low || f > high {
			continue
		}
		if d := math.Abs(f - worked); d < best {
			window, best = w, d
		}
	}
	return Compaction{Known: true, Window: window, Left: window - CompactBuffer - c.Tokens}
}
