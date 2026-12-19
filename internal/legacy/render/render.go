package render

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/legacy/segment"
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
	// Disabled holds the segments and segment parts turned off, by name or
	// part path, such as "branch" or "model.effort". A segment turned off is
	// never called (S2).
	Disabled map[string]bool
	// Columns is the terminal's width, from the harness. A part that may be
	// cut is fitted to what is left of it, less Margin; zero leaves every
	// part at its own maximum (R2).
	Columns int
}

// Margin is the room the harness keeps beside the line: Claude Code cuts a
// line with … unless it is this much narrower than the terminal.
const Margin = 4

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
	width := 0 // of the line so far, without escape codes
	sep := " " + opt.Separator + " "
	for _, names := range v.Groups {
		var shown []string
		groupWidth := 0
		for _, name := range names {
			s, ok := segs[name]
			if !ok || opt.Disabled[name] {
				continue
			}
			out, err := call(s, in)
			if err != nil {
				failures = append(failures, err)
				continue
			}
			if v.WhenStyled[name] && out.Class == "" {
				continue
			}
			lead := 0
			switch {
			case len(shown) > 0:
				lead = 1
			case len(groups) > 0:
				lead = columns(sep)
			}
			budget := -1
			if opt.Columns > 0 {
				budget = opt.Columns - Margin - width - groupWidth - lead
			}
			if text, w := drawSegment(name, out, opt, budget); text != "" {
				shown = append(shown, text)
				if len(shown) > 1 {
					groupWidth++
				}
				groupWidth += w
			}
		}
		if len(shown) > 0 {
			if len(groups) > 0 {
				width += columns(sep)
			}
			width += groupWidth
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
			if opt.Disabled[name] {
				drew[name] = "disabled"
				continue
			}
			out, err := call(s, in)
			switch text, _ := drawSegment(name, out, opt, -1); {
			case err != nil:
				drew[name] = "failed: " + err.Error()
			case v.WhenStyled[name] && out.Class == "":
				drew[name] = "hidden: shown only when styled"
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

// piece is one segment part ready to draw: its text and how it joins.
type piece struct {
	text           string
	class          string
	emphasis       segment.Emphasis
	attach, option bool
	cut            *segment.Cut
}

// drawSegment joins a segment's parts, each styled, and returns the text and
// its width in columns. With a budget of zero or more, a part that may be cut
// is fitted to it: optional parts go first, then the part is cut, and with
// less room than its minimum the segment hides. A budget below zero means no
// limit beyond each part's own maximum.
func drawSegment(name string, out segment.Output, opt Options, budget int) (string, int) {
	pieces := resolve(name, out, opt)
	at := indexOfCut(pieces)
	if at < 0 {
		return join(pieces, opt)
	}
	c := *pieces[at].cut
	full := pieces[at].text
	if budget < 0 {
		pieces[at].text = cut(full, c)
		return join(pieces, opt)
	}
	want := columns(full)
	if c.Max > 0 {
		want = min(want, c.Max)
	}
	// room is what is left for the part that may be cut, after the others.
	room := func(ps []piece) int {
		_, all := join(ps, opt)
		return budget - (all - columns(ps[indexOfCut(ps)].text))
	}
	if kept := withoutOptional(pieces); len(kept) < len(pieces) && room(pieces) < want {
		pieces = kept
	}
	left := room(pieces)
	if left < c.Min {
		return "", 0
	}
	limit := c
	if c.Max <= 0 || left < c.Max {
		limit.Max = left
	}
	pieces[indexOfCut(pieces)].text = cut(full, limit)
	return join(pieces, opt)
}

// resolve turns a segment's parts into pieces: gauges drawn, text stripped of
// control characters, empty parts and parts turned off dropped.
func resolve(name string, out segment.Output, opt Options) []piece {
	var pieces []piece
	for _, p := range out.Parts {
		if opt.Disabled[name+"."+p.Name] {
			continue
		}
		text := p.Text
		if p.Gauge != nil {
			cells := p.Gauge.Cells
			if cells <= 0 {
				cells = opt.GaugeCells
			}
			text = gauge(p.Gauge.Percent, cells)
		} else {
			text = strip(text)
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
		pieces = append(pieces, piece{text: text, class: class, emphasis: emphasis, attach: p.Attach, option: p.Optional, cut: p.Cut})
	}
	return pieces
}

// join draws pieces with a space between, except before an attached one, and
// returns the text and its width in columns.
func join(pieces []piece, opt Options) (string, int) {
	var b strings.Builder
	w := 0
	for i, p := range pieces {
		if i > 0 && !p.attach {
			b.WriteString(" ")
			w++
		}
		b.WriteString(style(p.text, p.class, p.emphasis, opt.Color))
		w += columns(p.text)
	}
	return b.String(), w
}

func indexOfCut(pieces []piece) int {
	for i, p := range pieces {
		if p.cut != nil {
			return i
		}
	}
	return -1
}

func withoutOptional(pieces []piece) []piece {
	var ps []piece
	for _, p := range pieces {
		if !p.option {
			ps = append(ps, p)
		}
	}
	return ps
}

// columns is how wide text is in the terminal. Every glyph Luma HUD draws is
// one column wide; text from outside, such as a branch name, could hold wide
// characters, which are counted as one for now.
func columns(text string) int { return utf8.RuneCountInString(text) }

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
	case segment.ClassCritical, segment.ClassError:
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
