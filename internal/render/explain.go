package render

import (
	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Explain says what each segment drew for one update, by name: its text,
// its style class after it, or why it did not show. Debug mode logs it;
// ordinary updates never call it.
func Explain(groups []segment.Group, c config.Choices, in segment.Input) map[string]string {
	drew := map[string]string{}
	for _, g := range groups {
		shown, failures := Resolve(g.Segments, c, in)
		for _, s := range shown {
			text := s.Output.Text
			if s.Output.Gauge != nil {
				text = gauge(s.Output.Gauge.Percent, s.Output.Gauge.Cells)
			}
			if s.Class != "" {
				text += " (" + s.Class + ")"
			}
			drew[s.Segment.Name] = strip(text)
		}
		for _, s := range g.Segments {
			if _, ok := drew[s.Name]; ok {
				continue
			}
			p := prefs(c, s)
			switch {
			case !s.Required && c.Disabled[s.Facet()]:
				drew[s.Name] = "hidden: " + s.Facet() + " is off"
			case !s.Required && p.Show == segment.Never:
				drew[s.Name] = "hidden: set to never"
			default:
				drew[s.Name] = "hidden"
			}
		}
		for _, err := range failures {
			drew[g.Name] = "failed: " + err.Error()
		}
	}
	return drew
}

// Why a segment is hidden, as Pieces says.
const (
	HiddenFacetOff = "facet off" // its facet is off
	HiddenNever    = "never"     // set to never show
	HiddenAuto     = "auto"      // set to auto, and no condition it shows on is true
	HiddenWith     = "with"      // the segment it shows with is hidden
	HiddenNothing  = "nothing"   // it had nothing to show, such as no repository
)

// Piece is one segment for one update, as explain tells it: whether it
// shows and why not, its text and style class, and which of its conditions
// are true.
type Piece struct {
	Group   string
	Segment segment.Segment
	Prefs   config.Prefs
	Shown   bool
	Hidden  string
	Text    string
	Class   string
	True    []string
}

// Pieces is every segment for one update, in the composite's order, as
// Resolve decides it: what explain tells a person (ADR-0021).
func Pieces(groups []segment.Group, c config.Choices, in segment.Input) []Piece {
	var out []Piece
	for _, g := range groups {
		shown, _ := Resolve(g.Segments, c, in)
		drew := map[string]Shown{}
		for _, s := range shown {
			drew[s.Segment.Name] = s
		}
		for _, s := range g.Segments {
			p := Piece{Group: g.Name, Segment: s, Prefs: prefs(c, s)}
			if d, ok := drew[s.Name]; ok {
				p.Shown, p.Class = true, d.Class
				p.Text = strip(d.Output.Text)
				if d.Output.Gauge != nil {
					p.Text = gauge(d.Output.Gauge.Percent, d.Output.Gauge.Cells)
				}
				p.True = trueConditions(s, d.Output)
				out = append(out, p)
				continue
			}
			if o, err := call(s, in); err == nil {
				p.True = trueConditions(s, o)
				p.Text = strip(o.Text)
				if o.Empty() {
					p.Hidden = HiddenNothing
				}
			}
			switch {
			case !s.Required && c.Disabled[s.Facet()]:
				p.Hidden = HiddenFacetOff
			case !s.Required && p.Prefs.Show == segment.Never:
				p.Hidden = HiddenNever
			case p.Hidden == HiddenNothing:
			case s.With != "" && !p.shownIn(drew, s.With):
				p.Hidden = HiddenWith
			default:
				p.Hidden = HiddenAuto
			}
			out = append(out, p)
		}
	}
	return out
}

func (Piece) shownIn(drew map[string]Shown, name string) bool {
	_, ok := drew[name]
	return ok
}

// ColorName is the color a style class is drawn in, in everyday words, as
// the person sees it with their scheme; empty for no color.
func ColorName(class, scheme string) string {
	if scheme == "none" {
		return ""
	}
	switch class {
	case segment.ClassWarn, segment.ClassUnknown:
		return "amber"
	case segment.ClassCritical, segment.ClassError, segment.ClassRemoved:
		return "red"
	case segment.ClassAdded:
		return "green"
	}
	return ""
}
