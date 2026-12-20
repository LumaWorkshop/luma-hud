package render

import (
	"slices"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// noLimit is a budget that never shrinks a segment group: each text is cut
// only to its own Max.
const noLimit = -1

// piece is one shown segment ready to join: its text, plain, and how it is
// styled.
type piece struct {
	name     string
	text     string
	full     string // text before any cut, which a tighter cut starts from
	class    string
	emphasis segment.Emphasis
	shrink   *segment.Shrink
}

// pieces turns the shown segments into text: gauges drawn, control
// characters stripped, and any text longer than its Max cut to it.
func pieces(shown []Shown) []piece {
	ps := make([]piece, 0, len(shown))
	for _, s := range shown {
		text := s.Output.Text
		if s.Output.Gauge != nil {
			text = gauge(s.Output.Gauge.Percent, s.Output.Gauge.Cells)
		} else {
			text = strip(text)
		}
		full := text
		if sh := s.Output.Shrink; sh != nil && sh.Max > 0 {
			text = cut(text, sh.Max, sh.KeepKey)
		}
		ps = append(ps, piece{name: s.Segment.Name, text: text, full: full, class: s.Class, emphasis: s.Output.Emphasis, shrink: s.Output.Shrink})
	}
	return ps
}

// drawGroup joins a segment group's shown segments, and returns the text
// and its width in columns. With a budget of zero or more it shrinks to fit
// as the segment group's design allows: its Drops go first, in order, then
// a segment that may be cut is cut; it returns no text when even that is
// not enough. Blank space holds its join's place too, so the line does not
// move when the value arrives (R46).
func drawGroup(g segment.Group, shown []Shown, color bool, budget int) drawing {
	ps := pieces(shown)
	if budget >= 0 {
		for _, name := range g.Drops {
			if width(g, ps) <= budget {
				break
			}
			ps = slices.DeleteFunc(ps, func(p piece) bool { return p.name == name })
		}
		if over := width(g, ps) - budget; over > 0 {
			i := slices.IndexFunc(ps, func(p piece) bool { return p.shrink != nil })
			if i < 0 {
				return drawing{}
			}
			room := columns(ps[i].text) - over
			if room < ps[i].shrink.Min {
				return drawing{}
			}
			ps[i].text = cut(ps[i].full, room, ps[i].shrink.KeepKey)
		}
	}
	return join(g, ps, color)
}

func width(g segment.Group, ps []piece) int {
	return join(g, ps, false).width
}

// drawing is drawn text, its width in columns, and where each piece is in
// it, for the anatomy and explain.
type drawing struct {
	text  string
	width int
	spans []Span
}

// Span is where one shown segment sits in a line: its first column, from
// zero, and how many it takes, without the joins; Cut says its text was cut
// to fit.
type Span struct {
	Segment      string
	Start, Width int
	Cut          bool
}

// join draws pieces with their segment group's joins between them.
func join(g segment.Group, ps []piece, color bool) drawing {
	var b strings.Builder
	var spans []Span
	w := 0
	for i, p := range ps {
		isBlank := blank(p.text)
		if i > 0 {
			j := g.JoinOf(ps[i-1].name, p.name)
			if isBlank || blank(ps[i-1].text) {
				j = strings.Repeat(" ", columns(j))
			}
			b.WriteString(j)
			w += columns(j)
		}
		if isBlank {
			b.WriteString(p.text)
		} else {
			b.WriteString(style(p.text, p.class, p.emphasis, color))
			spans = append(spans, Span{Segment: p.name, Start: w, Width: columns(p.text), Cut: p.text != p.full})
		}
		w += columns(p.text)
	}
	return drawing{text: b.String(), width: w, spans: spans}
}

// blank reports text that is only blank space, holding a place.
func blank(text string) bool { return text != "" && strings.TrimSpace(text) == "" }
