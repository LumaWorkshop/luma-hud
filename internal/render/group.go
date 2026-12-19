package render

import (
	"slices"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Group is a segment group's design: data, never a person's settings
// (ADR-0018, P41). Its segments are never reordered or put on separate
// lines.
type Group struct {
	// Name is group.group_name, such as "group.model".
	Name string
	// Segments are its segments, in order.
	Segments []segment.Segment
	// Joins say what goes between two of its segments shown side by side;
	// a space when none says.
	Joins []Join
	// NoSeparatorAfter names the segment groups it follows with a space,
	// not the separator, when one of them is shown just before it (P40).
	NoSeparatorAfter []string
	// Backfill lets it move up to a gap on an earlier line (P30).
	Backfill bool
}

// Join is what goes between two segments of a segment group, After then
// Before, when both are shown side by side.
type Join struct {
	After, Before string
	Text          string
}

// join is the text between two shown segments of g.
func (g Group) join(after, before string) string {
	for _, j := range g.Joins {
		if j.After == after && j.Before == before {
			return j.Text
		}
	}
	return " "
}

// drawGroup draws the segments of g shown, joined, and returns the text and
// its width in columns, and the reasons any segments failed; empty text when
// none is shown. Blank space holds its join's place too, so the line does
// not move when the value arrives (R46).
func drawGroup(g Group, c Choices, in segment.Input, color bool) (string, int, []error) {
	shown, failures := Resolve(g.Segments, c, in)
	var b strings.Builder
	width := 0
	prev := ""
	prevBlank := false
	for i, s := range shown {
		text := s.Output.Text
		if s.Output.Gauge != nil {
			text = gauge(s.Output.Gauge.Percent, s.Output.Gauge.Cells)
		} else {
			text = strip(text)
		}
		isBlank := blank(text)
		if i > 0 {
			j := g.join(prev, s.Segment.Name)
			if isBlank || prevBlank {
				j = strings.Repeat(" ", columns(j))
			}
			b.WriteString(j)
			width += columns(j)
		}
		if isBlank {
			b.WriteString(text)
		} else {
			b.WriteString(style(text, s.Class, s.Output.Emphasis, color))
		}
		width += columns(text)
		prev, prevBlank = s.Segment.Name, isBlank
	}
	return b.String(), width, failures
}

// blank reports text that is only blank space, holding a place.
func blank(text string) bool { return text != "" && strings.TrimSpace(text) == "" }

// Options say how to draw the composite.
type Options struct {
	// Separator is the glyph between segment groups.
	Separator string
	// Color is false under NO_COLOR or the no-color scheme: no escape codes.
	Color bool
}

// Line draws segment groups, in priority order, as one line: the separator
// between them, or a space where a segment group follows one it names in
// NoSeparatorAfter. A segment group with nothing shown is left out, and the
// next one is joined to the one shown before it. It returns the reasons any
// segments failed.
func Line(groups []Group, c Choices, in segment.Input, opt Options) (string, []error) {
	var b strings.Builder
	var failures []error
	prev := ""
	for _, g := range groups {
		text, _, failed := drawGroup(g, c, in, opt.Color)
		failures = append(failures, failed...)
		if text == "" {
			continue
		}
		switch {
		case prev == "":
		case slices.Contains(g.NoSeparatorAfter, prev):
			b.WriteString(" ")
		default:
			b.WriteString(" " + opt.Separator + " ")
		}
		b.WriteString(text)
		prev = g.Name
	}
	return b.String(), failures
}
