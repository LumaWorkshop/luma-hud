package segment

// Group is a segment group's design: data, never a person's settings
// (ADR-0018, P41). Its segments are never reordered or put on separate
// lines.
type Group struct {
	// Name is group.group_name, such as "group.model".
	Name string
	// DesignVersion is the version of its design.md this code draws;
	// scripts/check warns when the design is ahead (docs/design/pipeline.md).
	DesignVersion int
	// Segments are its segments, in order.
	Segments []Segment
	// Joins say what goes between two of its segments shown side by side;
	// a space when none says.
	Joins []Join
	// NoSeparatorAfter names the segment groups it follows with a space,
	// not the separator, when one of them is shown just before it (P40).
	NoSeparatorAfter []string
	// Backfill lets it move up to a gap on an earlier line (P30).
	Backfill bool
	// StartsNewLine is its design's default for starts_new_line: it always
	// begins a line of its own, however many lines come before it
	// (research-lines.md, Segment groups placed lower).
	StartsNewLine bool
	// Drops are its segments that drop when it shrinks, first first, before
	// any segment is cut.
	Drops []string
}

// Join is what goes between two segments of a segment group, After then
// Before, when both are shown side by side.
type Join struct {
	After, Before string
	Text          string
}

// JoinOf is the text between two shown segments of g.
func (g Group) JoinOf(after, before string) string {
	for _, j := range g.Joins {
		if j.After == after && j.Before == before {
			return j.Text
		}
	}
	return " "
}

// Groups are the segment groups, in priority order: the composite's
// design, built with the settings about their values. Each joins as its
// design is built (docs/design/mvp-roadmap.md, phase 5, steps 7 to 9).
func Groups(set Settings) []Group {
	return []Group{Model(set), ContextOverview(set), UsageOverview(set), CostOverview(set), ProjectOverview(set), GitOverview(set), MetaOverview(set)}
}
