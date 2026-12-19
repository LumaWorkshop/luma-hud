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
