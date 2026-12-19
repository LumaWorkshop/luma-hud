package render

import (
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// style wraps text in the escape codes for its style class and emphasis.
// For now three colors serve the six classes (glossary, Style class):
// amber for warn and unknown, red for critical, error and removed, green
// for added. Without color it returns the text alone.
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
	case segment.ClassWarn, segment.ClassUnknown:
		codes = append(codes, "38;2;245;195;68") // amber, as Claude Code's own
	case segment.ClassCritical, segment.ClassError, segment.ClassRemoved:
		codes = append(codes, "31")
	case segment.ClassAdded:
		codes = append(codes, "32")
	}
	if len(codes) == 0 {
		return text
	}
	return "\x1b[" + strings.Join(codes, ";") + "m" + text + "\x1b[0m"
}

// gauge draws a percentage as shade on shade, filling whole cells and
// rounding down, so a full gauge means truly full.
func gauge(percent float64, cells int) string {
	filled := int(math.Floor(min(max(percent, 0), 100) / 100 * float64(cells)))
	return strings.Repeat("▓", filled) + strings.Repeat("░", cells-filled)
}

// escapes are terminal escape sequences whole: CSI, as ESC [ 31 m, and OSC,
// as ESC ] ... BEL, so none is left behind as text when its ESC goes.
var escapes = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)?|\x1b.?`)

// strip removes escape sequences, control characters and the marks that
// reorder text, so text from outside, such as a branch name, cannot
// recolor, hide or reverse the line (ADR-0019).
func strip(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			return -1
		case r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069, r == 0x200e, r == 0x200f, r == 0x061c:
			return -1
		}
		return r
	}, escapes.ReplaceAllString(s, ""))
}

// columns is how wide text is in the terminal. Every glyph Luma HUD draws is
// one column wide; text from outside, such as a branch name, could hold wide
// characters, which are counted as one for now.
func columns(text string) int { return utf8.RuneCountInString(text) }

// Fallback is the line printed when nothing else can be: it names the
// command that explains what went wrong (R9).
func Fallback(color bool) string {
	return style("[Error]", segment.ClassError, segment.Normal, color) + " run: luma-hud doctor"
}
