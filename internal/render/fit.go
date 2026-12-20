package render

import (
	"slices"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Margin is the room the harness keeps beside the line: Claude Code cuts a
// line with … unless it is this much narrower than the terminal.
const Margin = 4

// Options say how to draw the composite.
type Options struct {
	// Separator is the glyph between segment groups.
	Separator string
	// Color is false under NO_COLOR or the no-color scheme: no escape codes.
	Color bool
	// Columns is the terminal's width, from the harness; zero draws one line
	// and fits nothing.
	Columns int
	// PreferredLineMax is layout.preferred_line_max: segment groups fall to
	// a new line while within it, and shrink only once falling would pass
	// it. It never hides anything (P24).
	PreferredLineMax int
}

// line is one line of the composite as it is filled.
type line struct {
	text  strings.Builder
	width int
	last  string // the segment group shown last on it
	spans []Span
}

// lead is what goes before segment group g on l: nothing at its start, a
// space after a segment group g names in NoSeparatorAfter, else the
// separator.
func (l *line) lead(g segment.Group, sep string) string {
	switch {
	case l.last == "":
		return ""
	case slices.Contains(g.NoSeparatorAfter, l.last):
		return " "
	}
	return " " + sep + " "
}

func (l *line) add(g segment.Group, d drawing, sep string) {
	lead := l.lead(g, sep)
	l.text.WriteString(lead + d.text)
	start := l.width + columns(lead)
	for _, s := range d.spans {
		s.Start += start
		l.spans = append(l.spans, s)
	}
	l.width = start + d.width
	l.last = g.Name
}

// DrawnLine is one line of a drawn composite: its text, and where each
// shown segment sits in it.
type DrawnLine struct {
	Text  string
	Spans []Span
}

// Compose draws the segment groups, in priority order, on as many lines as
// they need, and returns the lines and the reasons any segments failed. A
// segment group's segments always share a line (R37). One that does not
// fit falls whole to the next line while that stays within the preferred
// line max (R38); one with backfill may fill a gap on an earlier line (P30).
// At the max, it shrinks as its design allows (R39); if even that is not
// enough, the composite goes past the max, since nothing asked for is lost
// to fitting (R40). A segment group set to start from a lower line, as with
// starts_from_line = 2, is never placed or backfilled above it. A segment
// group wider than a whole line shrinks to it
// wherever it is (P29), and one that fits nowhere even shrunk is printed
// whole, for the terminal to deal with: nothing is hidden because it does
// not fit.
func Compose(groups []segment.Group, c config.Choices, in segment.Input, opt Options) ([]string, []error) {
	lines, failures := ComposeLines(groups, c, in, opt)
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.Text
	}
	return out, failures
}

// ComposeLines is Compose, with where each shown segment sits on its line.
func ComposeLines(groups []segment.Group, c config.Choices, in segment.Input, opt Options) ([]DrawnLine, []error) {
	var failures []error
	room := opt.Columns - Margin
	most := max(opt.PreferredLineMax, 1)
	var lines []*line
	for _, g := range groups {
		shown, failed := Resolve(g.Segments, c, in)
		failures = append(failures, failed...)
		if len(shown) == 0 {
			continue
		}
		full := drawGroup(g, shown, opt.Color, noLimit)
		w := full.width
		if opt.Columns <= 0 {
			if len(lines) == 0 {
				lines = append(lines, &line{})
			}
			lines[0].add(g, full, opt.Separator)
			continue
		}
		// A segment group that starts a new line begins one of its own after
		// every line before it, whatever their count (starts_new_line).
		if c.StartsNewLine[g.Name] {
			l := &line{}
			lines = append(lines, l)
			if w <= room {
				l.add(g, full, opt.Separator)
			} else if d := drawGroup(g, shown, opt.Color, room); d.text != "" {
				l.add(g, d, opt.Separator)
			} else {
				l.add(g, full, opt.Separator)
			}
			continue
		}
		// A segment group never sits above the line it starts from, and
		// backfills only from there down; lines above it are made, empty, if
		// it is the first to need them.
		from := max(c.StartsFromLine[g.Name], 1) - 1
		for len(lines) < from {
			lines = append(lines, &line{})
		}
		candidates := lines[from:]
		if !g.Backfill && len(candidates) > 0 {
			candidates = candidates[len(candidates)-1:]
		}
		if l := firstFit(candidates, g, w, room, opt.Separator); l != nil {
			l.add(g, full, opt.Separator)
			continue
		}
		if len(lines) >= most {
			if l, d := shrinkInto(candidates, g, shown, room, opt); l != nil {
				l.add(g, d, opt.Separator)
				continue
			}
		}
		l := &line{}
		lines = append(lines, l)
		if w <= room {
			l.add(g, full, opt.Separator)
			continue
		}
		if d := drawGroup(g, shown, opt.Color, room); d.text != "" {
			l.add(g, d, opt.Separator)
			continue
		}
		// It fits nowhere, even shrunk: print it whole and let the terminal
		// deal with it. Nothing is hidden because it does not fit (R40).
		l.add(g, full, opt.Separator)
	}
	out := make([]DrawnLine, 0, len(lines))
	for _, l := range lines {
		if l.last != "" {
			out = append(out, DrawnLine{Text: l.text.String(), Spans: l.spans})
		}
	}
	return out, failures
}

// firstFit is the first of lines a segment group w columns wide fits on
// whole, or nil.
func firstFit(lines []*line, g segment.Group, w, room int, sep string) *line {
	for _, l := range lines {
		if l.width+columns(l.lead(g, sep))+w <= room {
			return l
		}
	}
	return nil
}

// shrinkInto shrinks a segment group into the one of lines with the most
// room, so it is cut least, and returns that line and the text; nil when
// it cannot shrink enough for any of them.
func shrinkInto(lines []*line, g segment.Group, shown []Shown, room int, opt Options) (*line, drawing) {
	var best *line
	bestRoom := 0
	for _, l := range lines {
		if r := room - l.width - columns(l.lead(g, opt.Separator)); r > bestRoom {
			best, bestRoom = l, r
		}
	}
	if best == nil {
		return nil, drawing{}
	}
	d := drawGroup(g, shown, opt.Color, bestRoom)
	if d.text == "" {
		return nil, drawing{}
	}
	return best, d
}

// Line draws the segment groups as one line, fitting nothing: Compose with
// no width.
func Line(groups []segment.Group, c config.Choices, in segment.Input, opt Options) (string, []error) {
	opt.Columns = 0
	lines, failures := Compose(groups, c, in, opt)
	return strings.Join(lines, "\n"), failures
}
