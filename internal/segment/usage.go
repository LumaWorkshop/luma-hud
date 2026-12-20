package segment

import (
	"fmt"
	"math"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// UsageOverview is group.usage_overview: the five-hour window, always, and
// the seven-day window when relevant, each a label and a percent colored by
// pace (docs/design/segment-groups/usage_overview/design.md).
func UsageOverview(set Settings) Group {
	five := func(in Input) (*snapshot.Window, []string) {
		return in.Snapshot.FiveHour, fiveHourConditions(in.Values.FiveHourWindow, set)
	}
	seven := func(in Input) (*snapshot.Window, []string) {
		return in.Snapshot.SevenDay, paceConditions(in.Values.SevenDayWindow)
	}
	return Group{
		Name:          "group.usage_overview",
		DesignVersion: 1,
		Segments: []Segment{
			worded(usageLabel("usage.five_hour_label", "5h", "usage.five_hour", Always, fiveHourConditionList(), five),
				"five-hour label", "Names the five-hour usage window, before its percent."),
			worded(usagePercent("usage.five_hour", Always, fiveHourConditionList(), five),
				"five-hour usage", "How much of your subscription's five-hour usage limit you have used, until it resets."),
			worded(usageLabel("usage.seven_day_label", "7d", "usage.seven_day", Always, paceConditionList(), seven),
				"seven-day label", "Names the seven-day usage window, before its percent."),
			worded(usagePercent("usage.seven_day", Auto, paceConditionList(), seven),
				"seven-day usage", "How much of your subscription's weekly usage limit you have used, until it resets."),
		},
		Backfill: true,
	}
}

// paceConditionList are a usage window's conditions about pace.
func paceConditionList() []Condition {
	return []Condition{
		{Name: "off_pace", Label: "off pace", About: "Using the window faster than an even pace through it would.", Tag: TagWarn, Ticked: true},
		{Name: "wont_make_it", Label: "won't make it", About: "At this rate, the limit will be reached before the window resets.", Tag: TagCritical, Ticked: true},
	}
}

// fiveHourConditionList adds the five-hour window's conditions about its
// reset: before_reset and after_reset only show it; around_reset colors it,
// never at its default of 0 minutes.
func fiveHourConditionList() []Condition {
	return append(paceConditionList(),
		Condition{Name: "before_reset", Label: "just before reset", About: "In the last minutes before the five-hour window resets.", Tag: TagSituational},
		Condition{Name: "after_reset", Label: "just after reset", About: "In the first minutes after the five-hour window resets.", Tag: TagSituational},
		Condition{Name: "around_reset", Label: "around reset", About: "Within the minutes around the five-hour window's reset that are set to warn.", Tag: TagWarn, Ticked: true},
	)
}

func paceConditions(w collect.WindowState) []string {
	var names []string
	if w.OffPace {
		names = append(names, "off_pace")
	}
	if w.WontMakeIt {
		names = append(names, "wont_make_it")
	}
	return names
}

func fiveHourConditions(w collect.WindowState, set Settings) []string {
	names := paceConditions(w)
	if !w.ResetKnown {
		return names
	}
	if w.ToReset < set.ShownBeforeReset {
		names = append(names, "before_reset")
	}
	if w.SinceReset < set.ShownAfterReset {
		names = append(names, "after_reset")
	}
	if w.ToReset < set.WarnBeforeReset || w.SinceReset < set.WarnAfterReset {
		names = append(names, "around_reset")
	}
	return names
}

// usagePercent is a window's percent used, a whole number; hidden with no
// such window, as on an API-key account, before the first response, or for
// the moment the five-hour window resets.
func usagePercent(name string, show Choice, conds []Condition, read func(Input) (*snapshot.Window, []string)) Segment {
	return Segment{
		Name:       name,
		Show:       show,
		Conditions: conds,
		ColorWhen:  []string{ColorWarn},
		Needs:      []collect.Kind{collect.Clock},
		Render: func(in Input) Output {
			w, isTrue := read(in)
			if w == nil {
				return Output{}
			}
			return Output{Text: fmt.Sprintf("%d%%", int(math.Round(used(w.UsedPercent)))), True: isTrue}
		},
	}
}

// usageLabel names a window, shown with its percent and taking its
// conditions, so it can be colored too when asked.
func usageLabel(name, text, percent string, show Choice, conds []Condition, read func(Input) (*snapshot.Window, []string)) Segment {
	return Segment{
		Name:       name,
		Show:       show,
		Conditions: conds,
		ColorWhen:  []string{},
		With:       percent,
		Needs:      []collect.Kind{collect.Clock},
		Render: func(in Input) Output {
			w, isTrue := read(in)
			if w == nil {
				return Output{}
			}
			return Output{Text: text, True: isTrue}
		},
	}
}
