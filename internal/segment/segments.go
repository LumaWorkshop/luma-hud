package segment

import (
	"fmt"
	"math"

	"github.com/lumaworkshop/luma-hud/internal/collect"
)

// Model shows which model is working and how hard it is thinking. The
// effort part, parentheses included, hides when effort is unknown.
func Model() Segment {
	return Segment{
		Name: "model",
		Render: func(in Input) Output {
			s := in.Snapshot
			if s.Model == "" {
				return Output{}
			}
			parts := []Part{{Name: "name", Text: s.Model}}
			if s.Effort != "" {
				parts = append(parts, Part{Name: "effort", Text: "(" + s.Effort + ")"})
			}
			return Output{Parts: parts}
		},
	}
}

// Context shows context used as a gauge and a percentage. The percent
// carries the color: yellow once the session starts to degrade, red when
// compaction is close. It never hides: while context used is unknown, before
// the first response or after /clear, it shows an empty gauge and "--%", dim,
// so the line does not jump when the value arrives.
func Context(cells int) Segment {
	return Segment{
		Name: "context",
		Render: func(in Input) Output {
			c := in.Snapshot.Context
			if !c.Known {
				return Output{Emphasis: Dim, Parts: []Part{
					{Name: "gauge", Gauge: &Gauge{Percent: 0, Cells: cells}},
					{Name: "percent", Text: "--%", Value: true},
				}}
			}
			used := min(max(c.UsedPercent, 0), 100)
			return Output{Class: ClassFor(in.Values.Context), Parts: []Part{
				{Name: "gauge", Gauge: &Gauge{Percent: used, Cells: cells}},
				{Name: "percent", Text: percent(used), Value: true},
			}}
		},
	}
}

// FiveHour shows the five-hour usage window. Its percent carries the color,
// by pace: whether you will make it to the reset.
func FiveHour() Segment {
	return Segment{
		Name:  "five_hour",
		Needs: []collect.Kind{collect.Clock},
		Render: func(in Input) Output {
			w := in.Snapshot.FiveHour
			if w == nil {
				return Output{}
			}
			return Output{Class: ClassFor(in.Values.FiveHour), Parts: []Part{
				{Name: "label", Text: "5h"},
				{Name: "percent", Text: percent(w.UsedPercent), Value: true},
			}}
		},
	}
}

// Cost shows the session's cost, on accounts without usage windows only:
// for subscribers it is not their bill. A subscriber's five-hour window
// vanishes for a moment when it resets, so any usage window, seven-day
// included, marks a subscription; and $0.00, as before a session's first
// response, shows nothing.
func Cost() Segment {
	return Segment{
		Name: "cost",
		Render: func(in Input) Output {
			s := in.Snapshot
			if s.FiveHour != nil || s.UsageWindows || s.Cost == nil || s.Cost.USD <= 0 {
				return Output{}
			}
			return Output{Parts: []Part{{Name: "amount", Text: fmt.Sprintf("$%.2f", s.Cost.USD), Value: true}}}
		},
	}
}

// percent is a whole-number percentage.
func percent(v float64) string {
	return fmt.Sprintf("%d%%", int(math.Round(v)))
}
