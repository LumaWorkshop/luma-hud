package segment

import (
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// Segment is one segment: handed data, it returns what it shows. Its fields
// other than Render are its design, as its segment group's design.md says,
// and never a person's settings (ADR-0019).
type Segment struct {
	// Name is the segment's name, facet.segment_name, such as
	// "model.effort"; also its settings key.
	Name string
	// Label is its name in plain words, a few of them, as the anatomy
	// writes it under the line, such as "five-hour usage".
	Label string
	// About says in plain words what it is and what it means, never how it
	// is set: the agent's and segments' words for it (research-knowledge.md).
	About string
	// Required segments always show, whatever a person's choice.
	Required bool
	// Show is the segment's default choice.
	Show Choice
	// Conditions are the conditions it offers, curated by Luma HUD.
	Conditions []Condition
	// ColorWhen is its default color_when: which of unknown, warn and
	// critical color it.
	ColorWhen []string
	// ColorUnlessShown is its default color_unless_shown: segments of its
	// segment group that, while shown, keep it plain.
	ColorUnlessShown []string
	// With names a segment of the same segment group it shows only while
	// that one is shown, as a label with its value; empty for none.
	With string
	// Needs lists the collected values it reads.
	Needs []collect.Kind
	// Render returns what it shows; an Output with no text and no gauge
	// hides it.
	Render func(Input) Output
}

// worded gives a segment its plain words, Label and About.
func worded(s Segment, label, about string) Segment {
	s.Label, s.About = label, about
	return s
}

// Facet is the facet the segment belongs to, the first part of its name.
func (s Segment) Facet() string {
	facet, _, _ := strings.Cut(s.Name, ".")
	return facet
}

// Condition is one of a segment's conditions.
type Condition struct {
	// Name is how the condition is written in show_when, such as
	// "off_pace".
	Name string
	// Label and About are its plain words, as a segment's are.
	Label, About string
	// Tag is warn, critical or situational.
	Tag Tag
	// Ticked conditions are in show_when by default.
	Ticked bool
}

// Input is everything a segment is handed. The settings about its value
// are given when it is built, as the numbers a condition takes.
type Input struct {
	Snapshot snapshot.Snapshot
	Values   collect.Values
	// View is the view in effect, from the settings: Luma HUD's own data,
	// for the meta facet.
	View View
}

// View is the view in effect, as the meta facet shows it.
type View struct {
	// Name is the view's name, or preset:<name> for a preset loaded so.
	Name string
	// Session is true when it was loaded for this session only.
	Session bool
	// Unsaved is true when it has changes not saved to it.
	Unsaved bool
}

// Output is what a segment returns.
type Output struct {
	// Text is plain text with its own decoration, never escape codes. Blank
	// space holds a place (R46).
	Text string
	// Gauge, when set, is drawn by the renderer in place of Text.
	Gauge *Gauge
	// Unknown says the value is unknown, as context used before the first
	// response.
	Unknown bool
	// True names the segment's conditions that are true now.
	True []string
	// ClassAs is the style class it takes when colored by warn or critical,
	// such as "removed"; empty for the level's own.
	ClassAs string
	// Emphasis is how loud it is; normal when not set.
	Emphasis Emphasis
	// Shrink, when set, is how its text may be cut; nil for never.
	Shrink *Shrink
}

// Shrink is how a segment's text may be cut. The renderer always cuts it to
// Max, and tighter only once falling to the next line would pass the
// preferred line max (ADR-0017); with less room than Min, the segment group
// cannot fit there.
type Shrink struct {
	Max, Min int
	// KeepKey cuts the middle but never through the first Jira-style key,
	// as the branch's.
	KeepKey bool
	// KeepStart cuts the end, keeping the start, as a view's name, where a
	// person's own name says most; otherwise the start goes.
	KeepStart bool
}

// Empty reports an output that hides its segment.
func (o Output) Empty() bool { return o.Text == "" && o.Gauge == nil }

// Choice is when a segment shows: never, always or auto (ADR-0017).
type Choice string

// The choices.
const (
	Never  Choice = "never"
	Always Choice = "always"
	// Auto shows the segment only while it is relevant: while any of its
	// ticked conditions is true.
	Auto Choice = "auto"
)

// Tag is a condition's tag.
type Tag string

// The tags. Warn and critical conditions color a segment whose color_when
// asks for them; situational ones never color.
const (
	TagWarn        Tag = "warn"
	TagCritical    Tag = "critical"
	TagSituational Tag = "situational"
)

// The values color_when lists. Warn brings critical with it, as a log
// level includes the levels above it; unknown stands apart.
const (
	ColorUnknown  = "unknown"
	ColorWarn     = "warn"
	ColorCritical = "critical"
)

// The style classes (glossary, Style class). A class the color scheme does
// not define renders plain.
const (
	ClassWarn     = "warn"
	ClassCritical = "critical"
	ClassError    = "error"
	ClassUnknown  = "unknown"
	ClassAdded    = "added"
	ClassRemoved  = "removed"
)

// Emphasis is how loud a segment is.
type Emphasis int

// The emphases. The zero value is not set, and draws as normal.
const (
	EmphasisUnset Emphasis = iota
	Dim
	Normal
	Strong
)

// Gauge is a gauge's props.
type Gauge struct {
	// Percent is how full, 0 to 100.
	Percent float64
	// Cells is how many cells.
	Cells int
}
