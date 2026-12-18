package render

import "github.com/lumaworkshop/luma-hud/internal/segment"

// View is a view's definition: data, never code (ADR-0014).
type View struct {
	// Name is the view's full name, such as "slim.core".
	Name string
	// Groups is the view layout: segment groups, each a list of segment
	// names. Segments in a group join with a space; the separator falls
	// between groups.
	Groups [][]string
}

// SlimCore is the default slim view, as its accepted mockup shows
// (docs/design/views/slim.core/mockup.md).
func SlimCore() View {
	return View{
		Name:   "slim.core",
		Groups: [][]string{{"model", "context"}, {"five_hour", "cost"}, {"branch"}},
	}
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
