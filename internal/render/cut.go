package render

import (
	"regexp"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// jiraKey finds a Jira-style key, in any case, followed by a separator or
// the end: a letter, 1 to 9 letters, digits or underscores, a hyphen, and 1
// to 7 digits. Go has no lookbehind, so the boundaries are matched and the
// key taken from the first group.
var jiraKey = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])([a-z][a-z0-9_]{1,9}-[0-9]{1,7})(?:[-/_]|$)`)

// ellipsis marks where text was cut.
const ellipsis = "…"

// cut shortens text to width, keeping what tells branches apart first:
// with keepKey, the first Jira-style key, then the end, then the start;
// without one, the end. See docs/design/segment-groups/git_overview/
// design.md, Shrinking. Never wider than width.
func cut(text string, width int, keepKey bool) string {
	r := []rune(text)
	switch {
	case width <= 0 || len(r) <= width:
		return text
	case width == 1:
		return ellipsis
	case keepKey:
		return cutKeepingKey(r, width)
	}
	return tail(r, width)
}

// cutAs cuts text to width as a segment's Shrink says: keeping the start,
// or as cut does.
func cutAs(text string, width int, sh *segment.Shrink) string {
	r := []rune(text)
	if sh.KeepStart && width > 1 && len(r) > width {
		return string(r[:width-1]) + ellipsis
	}
	return cut(text, width, sh.KeepKey)
}

// tail keeps the end, after an ellipsis.
func tail(r []rune, width int) string {
	return ellipsis + string(r[len(r)-(width-1):])
}

// cutKeepingKey keeps the first Jira-style key whole, then as much of the
// end as fits, and the start only once the key and the whole end fit. With
// no key, or no room for it, the end alone.
func cutKeepingKey(r []rune, width int) string {
	m := jiraKey.FindStringSubmatchIndex(string(r))
	if m == nil {
		return tail(r, width)
	}
	// Byte offsets to rune offsets.
	start := len([]rune(string(r)[:m[2]]))
	end := len([]rune(string(r)[:m[3]]))
	switch fromKey := len(r) - start; {
	case fromKey+1 <= width:
		// The key and the whole end fit: the start takes what is left.
		return string(r[:width-1-fromKey]) + ellipsis + string(r[start:])
	case end-start+3 <= width:
		// The key, then as much of the end as fits.
		return ellipsis + string(r[start:end]) + ellipsis + string(r[len(r)-(width-2-(end-start)):])
	case end-start+2 <= width:
		// The key alone, cut on both sides.
		return ellipsis + string(r[start:end]) + ellipsis
	case end-start+1 <= width:
		return ellipsis + string(r[start:end])
	case end-start == width:
		return string(r[start:end])
	}
	return tail(r, width)
}
