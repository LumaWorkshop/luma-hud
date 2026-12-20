package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// newSegmentsCommand is luma-hud segments: every segment a person could
// show, by facet, whether it is on, how it looks and what it shows
// (ADR-0021; agent-interface/plan.md, choice 7).
func newSegmentsCommand(e env) *cobra.Command {
	var f printFlags
	var filter string
	c := &cobra.Command{
		Use:         "segments",
		Short:       "List every segment: whether it shows, how it looks, what it is",
		Annotations: map[string]string{"group": groupSettings},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			facets, err := facetFilter(c.ErrOrStderr(), filter)
			if err != nil {
				return err
			}
			sweepSessions(e)
			return listSegments(e, c.OutOrStdout(), f, facets)
		},
	}
	c.Flags().StringVar(&f.session, "session", "", "Show how each looks in this session, by its id")
	c.Flags().StringVar(&filter, "filter", "", "Only some facets, such as facet=git,usage")
	return c
}

// facetFilter reads --filter facet=a,b; nil for no filter.
func facetFilter(w io.Writer, filter string) ([]string, error) {
	if filter == "" {
		return nil, nil
	}
	list, ok := strings.CutPrefix(filter, "facet=")
	if !ok || list == "" {
		_, _ = fmt.Fprintf(w, "--filter takes facet=, such as --filter facet=git,usage; got %s\n", filter)
		return nil, exitError(exitCouldNt)
	}
	known := facets()
	var out []string
	for _, f := range strings.Split(list, ",") {
		if !slices.Contains(known, f) {
			_, _ = fmt.Fprintf(w, "No facet is called %s\n  the facets: %s\n", f, strings.Join(known, ", "))
			return nil, exitError(exitCouldNt)
		}
		out = append(out, f)
	}
	return out, nil
}

// facets are the facets, in the composite's order.
func facets() []string {
	var out []string
	for _, g := range segment.Groups(segment.Settings{}) {
		for _, s := range g.Segments {
			if !slices.Contains(out, s.Facet()) {
				out = append(out, s.Facet())
			}
		}
	}
	return out
}

// listSegments prints each segment under its facet: its name, whether it
// shows, how it looks in the latest update, and what it is.
func listSegments(e env, out io.Writer, f printFlags, only []string) error {
	var pieces []render.Piece
	if d, err := drawUpdate(e, io.Discard, f, false); err == nil {
		pieces = render.Pieces(d.groups, d.resolved.Settings.Choices, d.in)
	} else {
		r := config.Resolve(e.getenv)
		pieces = render.Pieces(segment.Groups(r.Settings.Segments), r.Settings.Choices, segment.Input{})
	}
	nameWidth, showWidth, looksWidth := 0, len("required"), 0
	for _, p := range pieces {
		nameWidth = max(nameWidth, len(p.Segment.Name))
		looksWidth = max(looksWidth, columns(looks(p)))
	}
	facet := ""
	for _, p := range pieces {
		s := p.Segment
		if only != nil && !slices.Contains(only, s.Facet()) {
			continue
		}
		if s.Facet() != facet {
			if facet != "" {
				_, _ = fmt.Fprintln(out)
			}
			facet = s.Facet()
			_, _ = fmt.Fprintln(out, strings.ToUpper(facet))
		}
		l := looks(p)
		_, _ = fmt.Fprintf(out, "  %-*s  %-*s  %s%s  %s\n", nameWidth, s.Name, showWidth, showing(p), l,
			strings.Repeat(" ", looksWidth-columns(l)), s.About)
	}
	return nil
}

// showing is a segment's show setting as segments lists it: required,
// always, auto or never, or off with its facet.
func showing(p render.Piece) string {
	switch {
	case p.Segment.Required:
		return "required"
	case p.Hidden == render.HiddenFacetOff:
		return "off"
	}
	return string(p.Prefs.Show)
}

// looks is how a segment looks in the update, or - when it has nothing to
// show there.
func looks(p render.Piece) string {
	if strings.TrimSpace(p.Text) == "" {
		return "-"
	}
	return p.Text
}
