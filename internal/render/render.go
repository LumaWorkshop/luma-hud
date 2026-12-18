package render

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/segment"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// Options says how to draw a view.
type Options struct {
	// Separator is the glyph between segment groups.
	Separator string
	// Color is false under NO_COLOR: no escape codes at all.
	Color bool
	// GaugeCells is the gauge's default number of cells.
	GaugeCells int
	// Reach is how far a segment's style class reaches: ReachValue colors
	// only the part marked as the value, ReachSegment every part.
	Reach string
}

// How far a segment's style class reaches.
const (
	ReachValue   = "value"
	ReachSegment = "segment"
)

// errNothingShown means every segment hid or failed.
var errNothingShown = errors.New("no segment had anything to show")

// Draw renders a view to one composite line. It returns an error, and the
// reasons any segments failed, when nothing could be shown.
func Draw(v View, segs map[string]segment.Segment, in segment.Input, opt Options) (string, []error, error) {
	var groups []string
	var failures []error
	for _, names := range v.Groups {
		var shown []string
		for _, name := range names {
			s, ok := segs[name]
			if !ok {
				continue
			}
			out, err := call(s, in)
			if err != nil {
				failures = append(failures, err)
				continue
			}
			if text := drawSegment(out, opt); text != "" {
				shown = append(shown, text)
			}
		}
		if len(shown) > 0 {
			groups = append(groups, strings.Join(shown, " "))
		}
	}
	if len(groups) == 0 {
		return "", failures, errNothingShown
	}
	return strings.Join(groups, " "+opt.Separator+" "), failures, nil
}

// Explain says what each segment in v drew for one update: its text as
// drawn, "hidden", or why it failed. Debug mode logs it; ordinary updates
// never call it.
func Explain(v View, segs map[string]segment.Segment, in segment.Input, opt Options) map[string]string {
	drew := map[string]string{}
	for _, names := range v.Groups {
		for _, name := range names {
			s, ok := segs[name]
			if !ok {
				continue
			}
			out, err := call(s, in)
			switch text := drawSegment(out, opt); {
			case err != nil:
				drew[name] = "failed: " + err.Error()
			case text == "":
				drew[name] = "hidden"
			default:
				drew[name] = text
			}
		}
	}
	return drew
}

// Fallback is the line printed when nothing else can be: it names the
// command that explains what went wrong (R9).
func Fallback(color bool) string {
	return style("[Error]", segment.ClassError, segment.Normal, color) + " run: luma-hud doctor"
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

// drawSegment joins a segment's parts with spaces, each styled.
func drawSegment(out segment.Output, opt Options) string {
	var parts []string
	for _, p := range out.Parts {
		text := p.Text
		if p.Gauge != nil {
			cells := p.Gauge.Cells
			if cells <= 0 {
				cells = opt.GaugeCells
			}
			text = gauge(p.Gauge.Percent, cells)
		} else {
			text = strip(text)
			if p.Cut != nil {
				text = cut(text, *p.Cut)
			}
		}
		if text == "" {
			continue
		}
		class := p.Class
		if class == "" && (p.Value || opt.Reach == ReachSegment) {
			class = out.Class
		}
		emphasis := p.Emphasis
		if emphasis == segment.EmphasisUnset {
			emphasis = out.Emphasis
		}
		parts = append(parts, style(text, class, emphasis, opt.Color))
	}
	return strings.Join(parts, " ")
}

// gauge draws a percentage as shade on shade, filling whole cells and
// rounding down, so a full gauge means truly full.
func gauge(percent float64, cells int) string {
	filled := int(math.Floor(min(max(percent, 0), 100) / 100 * float64(cells)))
	return strings.Repeat("▓", filled) + strings.Repeat("░", cells-filled)
}

// style wraps text in the escape codes for its style class and emphasis, in
// the named-colors color scheme. Without color it returns the text alone.
func style(text, class string, emphasis segment.Emphasis, color bool) string {
	if !color {
		return text
	}
	var codes []string
	switch emphasis {
	case segment.Dim:
		codes = append(codes, "2")
	case segment.Strong:
		codes = append(codes, "1")
	case segment.EmphasisUnset, segment.Normal:
	}
	switch class {
	case segment.ClassWarn:
		codes = append(codes, "38;2;245;195;68") // amber, as Claude Code's own
	case segment.ClassError:
		codes = append(codes, "31")
	}
	if len(codes) == 0 {
		return text
	}
	return "\x1b[" + strings.Join(codes, ";") + "m" + text + "\x1b[0m"
}

// strip removes control characters, so text from outside, such as a branch
// name, cannot recolor or hide the line (ADR-0013).
func strip(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return -1
		}
		return r
	}, s)
}

// Inputs builds a segment's input from what the renderer gathered.
func Inputs(s snapshot.Snapshot, v collect.Values) segment.Input {
	return segment.Input{Snapshot: s, Values: v}
}
