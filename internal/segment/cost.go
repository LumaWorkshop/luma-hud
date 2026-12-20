package segment

import (
	"fmt"
	"math"
	"strconv"
)

// CostOverview is group.cost_overview: the session's cost, on accounts
// without usage windows (docs/design/segment-groups/cost_overview/design.md).
func CostOverview(set Settings) Group {
	return Group{
		Name:          "group.cost_overview",
		DesignVersion: 1,
		Segments:      []Segment{costSession(set)},
		Backfill:      true,
	}
}

// costSession is the session's cost. Hidden on a subscription, where it is
// not the bill (SGR19), and at $0.00, before the first response.
func costSession(set Settings) Segment {
	return Segment{
		Name:  "cost.session",
		Label: "session cost",
		About: "What this session has cost so far, on an account billed by use. Not shown on a subscription, where it is not your bill.",
		Show:  Always,
		Conditions: []Condition{
			{Name: "over_warn", Label: "over the warning amount", About: "The session has cost more than the amount set to warn at.", Tag: TagWarn, Ticked: true},
			{Name: "over_critical", Label: "over the critical amount", About: "The session has cost more than the amount set as critical.", Tag: TagCritical, Ticked: true},
		},
		ColorWhen: []string{ColorWarn},
		Render: func(in Input) Output {
			s := in.Snapshot
			if s.FiveHour != nil || s.SevenDay != nil || s.UsageWindows || s.Cost == nil {
				return Output{}
			}
			if s.Cost.USD <= 0 || s.Cost.USD > 1e12 {
				return Output{}
			}
			cents := int64(math.Round(s.Cost.USD * 100))
			if cents <= 0 {
				return Output{}
			}
			var isTrue []string
			shown := float64(cents) / 100
			if shown > set.CostWarnOver {
				isTrue = append(isTrue, "over_warn")
			}
			if shown > set.CostCriticalOver {
				isTrue = append(isTrue, "over_critical")
			}
			return Output{Text: Dollars(cents), True: isTrue}
		},
	}
}

// Dollars writes cents as dollars, two decimals: no separator below
// $10,000, where four digits read easily, and one from it.
func Dollars(cents int64) string {
	whole, frac := cents/100, cents%100
	digits := strconv.FormatInt(whole, 10)
	if whole >= 10_000 {
		var b []byte
		for i := range len(digits) {
			if i > 0 && (len(digits)-i)%3 == 0 {
				b = append(b, ',')
			}
			b = append(b, digits[i])
		}
		digits = string(b)
	}
	return fmt.Sprintf("$%s.%02d", digits, frac)
}
