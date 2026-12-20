package segment

import (
	"fmt"
	"math"
	"strings"
)

// ContextOverview is group.context_overview: the gauge, the percent, tokens
// and the auto-compact window, all about compaction
// (docs/design/segment-groups/context_overview/design.md).
func ContextOverview(set Settings) Group {
	return Group{
		Name:          "group.context_overview",
		DesignVersion: 2,
		Segments: []Segment{
			worded(contextGauge(set), "context gauge", "How full the model's context window is, as a bar."),
			worded(contextPercent(set), "context used, as a share", "How full the model's context window is, as a percent."),
			worded(contextTokens(set), "context used", "How much of the conversation Claude Code is holding, in tokens."),
			worded(contextWindow(set), "where Claude Code compacts", "The size at which Claude Code compacts the conversation, replacing it with a summary to make room. Shown after the tokens, as in 168K/400K."),
		},
		Joins:            []Join{{After: "context.tokens", Before: "context.window", Text: "/"}},
		NoSeparatorAfter: []string{"group.model"},
	}
}

// compactionConditions are context's two conditions, the same for each of
// its segments.
func compactionConditions() []Condition {
	return []Condition{
		{Name: "compaction_coming", Label: "compaction coming", About: "Close enough to compaction to start finishing what you are doing.", Tag: TagWarn, Ticked: true},
		{Name: "compaction_close", Label: "compaction close", About: "So close to compaction that it is time to wrap up and save notes.", Tag: TagCritical, Ticked: true},
	}
}

// compaction is which of context's conditions are true: coming within the
// warn margin, close within the critical margin.
func compaction(in Input, set Settings) []string {
	c := in.Values.Compaction
	if !c.Known {
		return nil
	}
	var names []string
	if c.Left < set.WarnMargin {
		names = append(names, "compaction_coming")
	}
	if c.Left < set.CriticalMargin {
		names = append(names, "compaction_close")
	}
	return names
}

// unknownContext is a context segment while context used is unknown, before
// the first response or after /clear: dim, holding its place.
func unknownContext(text string) Output {
	return Output{Text: text, Unknown: true, Emphasis: Dim}
}

func contextGauge(set Settings) Segment {
	return Segment{
		Name:             "context.gauge",
		Show:             Always,
		Conditions:       compactionConditions(),
		ColorWhen:        []string{},
		ColorUnlessShown: []string{},
		Render: func(in Input) Output {
			c := in.Snapshot.Context
			if !c.Known {
				out := unknownContext("")
				out.Gauge = &Gauge{Percent: 0, Cells: set.GaugeCells}
				return out
			}
			return Output{Gauge: &Gauge{Percent: used(c.UsedPercent), Cells: set.GaugeCells}, True: compaction(in, set)}
		},
	}
}

func contextPercent(set Settings) Segment {
	return Segment{
		Name:             "context.percent",
		Show:             Never,
		Conditions:       compactionConditions(),
		ColorWhen:        []string{ColorWarn},
		ColorUnlessShown: []string{},
		Render: func(in Input) Output {
			c := in.Snapshot.Context
			if !c.Known {
				return unknownContext(blankSpace(2)) // a first percent, such as 5%
			}
			return Output{Text: fmt.Sprintf("%d%%", int(math.Round(used(c.UsedPercent)))), True: compaction(in, set)}
		},
	}
}

func contextTokens(set Settings) Segment {
	return Segment{
		Name:             "context.tokens",
		Show:             Always,
		Conditions:       compactionConditions(),
		ColorWhen:        []string{ColorWarn},
		ColorUnlessShown: []string{"context.percent"},
		Render: func(in Input) Output {
			c := in.Snapshot.Context
			if !c.Known {
				return unknownContext(blankSpace(3)) // a first count, such as 20K
			}
			return Output{Text: Tokens(c.Tokens), True: compaction(in, set)}
		},
	}
}

// contextWindow is the auto-compact window, shown only with tokens: alone it
// would read as tokens.
func contextWindow(set Settings) Segment {
	return Segment{
		Name:             "context.window",
		Show:             Always,
		Conditions:       compactionConditions(),
		ColorWhen:        []string{},
		ColorUnlessShown: []string{},
		With:             "context.tokens",
		Render: func(in Input) Output {
			if !in.Snapshot.Context.Known {
				return unknownContext(blankSpace(4)) // /400K, with its join
			}
			if !in.Values.Compaction.Known {
				return unknownContext(blankSpace(4))
			}
			return Output{Text: Tokens(in.Values.Compaction.Window), True: compaction(in, set)}
		},
	}
}

// used is a share kept between 0 and 100.
func used(percent float64) float64 { return min(max(percent, 0), 100) }

// blankSpace holds a place for a value coming soon (R46).
func blankSpace(columns int) string { return strings.Repeat(" ", columns) }

// Tokens writes a count in thousands below a million, 168K, and in millions
// with one decimal from a million, 1.0M, both rounded down.
func Tokens(n int) string {
	if n < 1_000_000 {
		return fmt.Sprintf("%dK", n/1000)
	}
	return fmt.Sprintf("%d.%dM", n/1_000_000, n%1_000_000/100_000)
}
