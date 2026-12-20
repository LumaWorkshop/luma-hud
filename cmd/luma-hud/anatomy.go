package main

import (
	"fmt"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// anatomy is the composite with each piece named under it (glossary,
// Anatomy; agent-interface/research.md, D2): carets under each piece, then
// a line down to its name. For one or two lines, each line is named under
// itself; for three or more, numbers under every line, with one key at
// the end.
func anatomy(d drawn) string {
	labels := map[string]string{}
	for _, g := range d.groups {
		for _, s := range g.Segments {
			labels[s.Name] = s.Label
		}
	}
	var b strings.Builder
	if len(d.lines) <= 2 {
		for i, l := range d.lines {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString(l.Text + "\n" + carets(l.Spans) + "\n")
			for k := len(l.Spans) - 1; k >= 0; k-- {
				row := bars(l.Spans[:k])
				row += strings.Repeat(" ", l.Spans[k].Start-columns(row)) + "└ " + labels[l.Spans[k].Segment]
				b.WriteString(row + "\n")
			}
		}
		return b.String()
	}
	n := 0
	var key []string
	for _, l := range d.lines {
		b.WriteString(l.Text + "\n" + carets(l.Spans) + "\n")
		var row strings.Builder
		for _, s := range l.Spans {
			n++
			num := fmt.Sprint(n)
			if pad := s.Start - columns(row.String()); pad > 0 {
				row.WriteString(strings.Repeat(" ", pad))
			} else if row.Len() > 0 {
				row.WriteString(" ")
			}
			row.WriteString(num)
			key = append(key, fmt.Sprintf("%2d  %s", n, labels[s.Segment]))
		}
		b.WriteString(row.String() + "\n")
	}
	b.WriteString("\n" + strings.Join(key, "\n") + "\n")
	return b.String()
}

// carets marks how far each piece reaches.
func carets(spans []render.Span) string {
	var b strings.Builder
	for _, s := range spans {
		b.WriteString(strings.Repeat(" ", s.Start-columns(b.String())))
		b.WriteString(strings.Repeat("^", s.Width))
	}
	return b.String()
}

// bars draws a line down from the start of each piece still to be named.
func bars(spans []render.Span) string {
	var b strings.Builder
	for _, s := range spans {
		b.WriteString(strings.Repeat(" ", s.Start-columns(b.String())))
		b.WriteString("│")
	}
	return b.String()
}

// segmentNamed is the segment of the drawn groups with that name.
func (d drawn) segmentNamed(name string) (segment.Segment, bool) {
	for _, g := range d.groups {
		for _, s := range g.Segments {
			if s.Name == name {
				return s, true
			}
		}
	}
	return segment.Segment{}, false
}
