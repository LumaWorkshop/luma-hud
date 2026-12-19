package render

import (
	"fmt"
	"slices"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Prefs are a person's settings for one segment. A nil list, or an empty
// Show, takes the segment's default; an empty list that is not nil is
// itself a setting, as color_when = [].
type Prefs struct {
	Show             segment.Choice
	ShowWhen         []string
	ColorWhen        []string
	ColorUnlessShown []string
}

// Choices are a person's settings about what shows: each segment's, by
// name, and the facets turned off.
type Choices struct {
	Segments map[string]Prefs
	// Disabled holds the facets turned off, by name, such as "git". A facet
	// off hides its segments and leaves their own settings as they are.
	Disabled map[string]bool
}

// prefs are a segment's settings in effect: the person's over its defaults.
func (c Choices) prefs(s segment.Segment) Prefs {
	p := Prefs{Show: s.Show, ColorWhen: s.ColorWhen, ColorUnlessShown: s.ColorUnlessShown}
	if p.Show == "" {
		p.Show = segment.Always
	}
	for _, cond := range s.Conditions {
		if cond.Ticked {
			p.ShowWhen = append(p.ShowWhen, cond.Name)
		}
	}
	set, ok := c.Segments[s.Name]
	if !ok {
		return p
	}
	if set.Show != "" {
		p.Show = set.Show
	}
	if set.ShowWhen != nil {
		p.ShowWhen = set.ShowWhen
	}
	if set.ColorWhen != nil {
		p.ColorWhen = set.ColorWhen
	}
	if set.ColorUnlessShown != nil {
		p.ColorUnlessShown = set.ColorUnlessShown
	}
	return p
}

// Shown is a segment that shows, with what it returned and the style class
// it takes, empty for none.
type Shown struct {
	Segment segment.Segment
	Output  segment.Output
	Class   string
}

// Resolve decides which of a segment group's segments show, and which style
// class each takes, and returns those shown in the segment group's order,
// and the reasons any segments failed. Showing and color are apart: show
// and show_when decide whether a segment shows; color_when colors a shown
// one by any of its true conditions, ticked or not; color never makes a
// segment show. A segment that cannot show is never called.
func Resolve(segs []segment.Segment, c Choices, in segment.Input) ([]Shown, []error) {
	r := resolver{segs: segs, c: c, in: in, state: make([]visit, len(segs)), outs: make([]segment.Output, len(segs))}
	for i := range segs {
		r.show(i)
	}
	names := map[string]bool{}
	for i, s := range segs {
		if r.state[i] == shown {
			names[s.Name] = true
		}
	}
	var out []Shown
	for i, s := range segs {
		if r.state[i] == shown {
			out = append(out, Shown{Segment: s, Output: r.outs[i], Class: class(s, r.outs[i], c.prefs(s), names)})
		}
	}
	return out, r.failures
}

// visit is how far a segment has been resolved.
type visit int

const (
	unvisited visit = iota
	visiting
	shown
	hidden
)

type resolver struct {
	segs     []segment.Segment
	c        Choices
	in       segment.Input
	state    []visit
	outs     []segment.Output
	failures []error
}

// show resolves segment i, first resolving the segment it shows with.
func (r *resolver) show(i int) bool {
	switch r.state[i] {
	case shown:
		return true
	case hidden, visiting:
		return false
	case unvisited:
	}
	r.state[i] = visiting
	ok := r.decide(i)
	r.state[i] = hidden
	if ok {
		r.state[i] = shown
	}
	return ok
}

func (r *resolver) decide(i int) bool {
	s := r.segs[i]
	p := r.c.prefs(s)
	if !s.Required && (r.c.Disabled[s.Facet()] || p.Show == segment.Never) {
		return false
	}
	if s.With != "" {
		j := slices.IndexFunc(r.segs, func(o segment.Segment) bool { return o.Name == s.With })
		if j < 0 || !r.show(j) {
			return false
		}
	}
	out, err := call(s, r.in)
	if err != nil {
		r.failures = append(r.failures, err)
		return false
	}
	if out.Empty() {
		return false
	}
	if !s.Required && p.Show == segment.Auto && !slices.ContainsFunc(trueConditions(s, out), func(name string) bool {
		return slices.Contains(p.ShowWhen, name)
	}) {
		return false
	}
	r.outs[i] = out
	return true
}

// class is the style class a shown segment takes, by its color_when and
// color_unless_shown; empty for none.
func class(s segment.Segment, out segment.Output, p Prefs, shownNames map[string]bool) string {
	for _, name := range p.ColorUnlessShown {
		if shownNames[name] {
			return ""
		}
	}
	if out.Unknown {
		if slices.Contains(p.ColorWhen, segment.ColorUnknown) {
			return segment.ClassUnknown
		}
		return ""
	}
	var level segment.Tag
	for _, name := range trueConditions(s, out) {
		switch tagOf(s, name) {
		case segment.TagCritical:
			level = segment.TagCritical
		case segment.TagWarn:
			if level == "" {
				level = segment.TagWarn
			}
		case segment.TagSituational:
		}
	}
	colored := false
	switch level {
	case segment.TagCritical:
		colored = slices.Contains(p.ColorWhen, segment.ColorCritical) || slices.Contains(p.ColorWhen, segment.ColorWarn)
	case segment.TagWarn:
		colored = slices.Contains(p.ColorWhen, segment.ColorWarn)
	case segment.TagSituational:
	}
	switch {
	case !colored:
		return ""
	case out.ClassAs != "":
		return out.ClassAs
	}
	return string(level)
}

// trueConditions are the true conditions a segment returned that it
// declares; any other name is ignored.
func trueConditions(s segment.Segment, out segment.Output) []string {
	var names []string
	for _, name := range out.True {
		if tagOf(s, name) != "" {
			names = append(names, name)
		}
	}
	return names
}

func tagOf(s segment.Segment, name string) segment.Tag {
	for _, c := range s.Conditions {
		if c.Name == name {
			return c.Tag
		}
	}
	return ""
}

// call runs a segment, turning a panic into an error so one segment cannot
// take the line with it.
func call(s segment.Segment, in segment.Input) (out segment.Output, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("segment %s failed: %v", s.Name, r)
		}
	}()
	return s.Render(in), nil
}
