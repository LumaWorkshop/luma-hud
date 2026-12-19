package render

import "github.com/lumaworkshop/luma-hud/internal/legacy/segment"

// View is a view's definition: data, never code (ADR-0014).
type View struct {
	// Name is the view's full name, such as "slim.core".
	Name string
	// Groups is the view layout: segment groups, each a list of segment
	// names. Segments in a group join with a space; the separator falls
	// between groups.
	Groups [][]string
	// WhenStyled names segments shown only when they carry a style class,
	// such as the five-hour window in slim.minimal, which joins the line
	// only when it is warn or critical.
	WhenStyled map[string]bool
}

// SlimCore is the default slim view, as its accepted mockup shows
// (docs/design/views/slim.core/mockup.md).
func SlimCore() View {
	return View{
		Name:   "slim.core",
		Groups: [][]string{{"model", "context"}, {"five_hour", "cost"}, {"branch"}},
	}
}

// SlimMinimal is the smaller slim view, for narrow panes: model and context,
// and the five-hour window only when it needs acting on
// (docs/design/views/slim.minimal/mockup.md).
func SlimMinimal() View {
	return View{
		Name:       "slim.minimal",
		Groups:     [][]string{{"model", "context"}, {"five_hour"}},
		WhenStyled: map[string]bool{"five_hour": true},
	}
}

// ViewNamed is the view slim.default names; slim.core for any other name.
func ViewNamed(name string) View {
	if name == "slim.minimal" {
		return SlimMinimal()
	}
	return SlimCore()
}

// Segments are the segments Luma HUD knows, by name.
func Segments(gaugeCells, branchCap int) map[string]segment.Segment {
	all := []segment.Segment{
		segment.Model(),
		segment.Context(gaugeCells),
		segment.FiveHour(),
		segment.Cost(),
		segment.Branch(branchCap),
	}
	byName := make(map[string]segment.Segment, len(all))
	for _, s := range all {
		byName[s.Name] = s
	}
	return byName
}
