package segment

import (
	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// Segment is one unit of the composite: handed data, it returns segment
// parts. It never fetches (ADR-0013).
type Segment struct {
	// Name is the segment's name and the first half of its part paths.
	Name string
	// Needs lists the collected values the segment reads.
	Needs []collect.Kind
	// Render returns the segment's parts; none hides the segment.
	Render func(Input) Output
}

// Input is everything a segment is handed.
type Input struct {
	Snapshot snapshot.Snapshot
	Values   collect.Values
}

// Output is what a segment returns. A segment part with no class or
// emphasis takes the segment's.
type Output struct {
	Parts    []Part
	Class    string
	Emphasis Emphasis
}

// Part is one segment part.
type Part struct {
	// Name forms the part path with the segment's name, such as
	// "model.effort".
	Name string
	// Text is plain text with its own decoration, never escape codes. An
	// empty text hides the part.
	Text string
	// Class is the style class, which sets color; empty takes the segment's.
	Class string
	// Emphasis is how loud the part is; zero takes the segment's.
	Emphasis Emphasis
	// Gauge, when set, is drawn by the renderer in place of Text.
	Gauge *Gauge
	// Cut, when set, is how the renderer may cut Text.
	Cut *Cut
	// Value marks the part that is the segment's value, such as its percent.
	// When color reaches only the value, the segment's style class colors
	// this part alone.
	Value bool
	// Attach draws the part right after the one before it, with no space,
	// as the * in "main*".
	Attach bool
	// Optional parts are dropped first when the line is short of room, before
	// a part is cut.
	Optional bool
}

// The style classes. The set is open; a class the color scheme does not
// define renders plain. Critical is a threshold that says act now, though
// nothing is wrong; Error is something that went wrong.
const (
	ClassWarn     = "warn"
	ClassCritical = "critical"
	ClassError    = "error"
)

// Emphasis is how loud a segment or segment part is.
type Emphasis int

// The emphases. The zero value is not set: a part takes its segment's, and
// normal when neither sets one.
const (
	EmphasisUnset Emphasis = iota
	Dim
	Normal
	Strong
)

// Gauge is a gauge part's props.
type Gauge struct {
	// Percent is how full, 0 to 100.
	Percent float64
	// Cells is how many cells; zero is the renderer's default.
	Cells int
}

// CutStyle is how text that is too long is cut.
type CutStyle int

// The cut styles.
const (
	CutEnd CutStyle = iota + 1
	CutMiddle
	CutMiddleKeepKey
)

// Cut is how the renderer may cut a part's text. The renderer cuts it to Max,
// or tighter to fit the room the line has left; with less room than Min the
// segment hides.
type Cut struct {
	Max   int
	Min   int
	Style CutStyle
}

// ClassFor turns a level into a style class.
func ClassFor(l collect.Level) string {
	switch l {
	case collect.Warn:
		return ClassWarn
	case collect.Critical:
		return ClassCritical
	default:
		return ""
	}
}
