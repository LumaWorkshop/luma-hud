package render

import (
	"regexp"

	"github.com/lumaworkshop/luma-hud/internal/legacy/segment"
)

// jiraKey finds a Jira-style key, in any case, followed by a separator or
// the end: a letter, 1 to 9 letters, digits or underscores, a hyphen, and 1
// to 7 digits. Go has no lookbehind, so the boundaries are matched and the
// key taken from the first group.
var jiraKey = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])([a-z][a-z0-9_]{1,9}-[0-9]{1,7})(?:[-/_]|$)`)

// ellipsis marks where text was cut.
const ellipsis = "…"

// cut shortens text to its maximum width in its cut style. See
// docs/design/segment-groups/git_overview/research.md, Truncating long
// branch names.
func cut(text string, c segment.Cut) string {
	r := []rune(text)
	if c.Max <= 0 || len(r) <= c.Max {
		return text
	}
	if c.Max == 1 {
		return ellipsis
	}
	switch c.Style {
	case segment.CutEnd:
		return string(r[:c.Max-1]) + ellipsis
	case segment.CutMiddleKeepKey:
		return cutKeepingKey(r, c.Max)
	case segment.CutMiddle:
		return middle(r, c.Max)
	default:
		return middle(r, c.Max)
	}
}

// middle keeps the start and the end, with an ellipsis between.
func middle(r []rune, width int) string {
	head := (width - 1) / 2
	tail := width - 1 - head
	return string(r[:head]) + ellipsis + string(r[len(r)-tail:])
}

// cutKeepingKey cuts the middle, but never through the first Jira-style key.
func cutKeepingKey(r []rune, width int) string {
	m := jiraKey.FindStringSubmatchIndex(string(r))
	if m == nil {
		return middle(r, width)
	}
	// Byte offsets to rune offsets.
	start := len([]rune(string(r)[:m[2]]))
	end := len([]rune(string(r)[:m[3]]))
	head := (width - 1) / 2
	tail := width - 1 - head
	switch {
	case end <= head || start >= len(r)-tail:
		// The middle cut already keeps the key whole.
		return middle(r, width)
	case end <= width-2:
		// Keep the start through the key, then the tail.
		return string(r[:end]) + ellipsis + string(r[len(r)-(width-1-end):])
	case len(r)-start <= width-1:
		// The key sits late: drop what comes before it.
		return ellipsis + string(r[len(r)-(width-1):])
	default:
		// A long name with the key in the middle: cut on both sides.
		key := r[start:end]
		rest := max(width-2-len(key), 0)
		return ellipsis + string(key) + ellipsis + string(r[len(r)-rest:])
	}
}
