package render

import "testing"

// TestCutNeverWider checks a cut is never wider than its room, at every
// width, whatever the name and wherever its key (R2).
func TestCutNeverWider(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals",
		"LUMA-1234-make-the-gauge-adapt-to-narrow-terminals",
		"make-the-gauge-adapt-to-narrow-terminals-LUMA-1234",
		"feature/ABCDEFGHIJ-1234567-a-very-long-key",
		"claude/fix-render-deadline-a1b2c3d4e5",
	} {
		for width := 1; width <= 60; width++ {
			for _, keep := range []bool{true, false} {
				if got := cut(name, width, keep); len([]rune(got)) > width {
					t.Errorf("%q at %d: %q is %d wide", name, width, got, len([]rune(got)))
				}
			}
		}
	}
}

// TestCutKeepsKeyThenEndThenStart checks the order a cut keeps a branch
// in: the key, then the end, then the start; with no key, the end.
func TestCutKeepsKeyThenEndThenStart(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		width int
		want  string
	}{
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 9, "LUMA-1234"},
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 10, "…LUMA-1234"},
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 11, "…LUMA-1234…"},
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 16, "…LUMA-1234…inals"},
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 19, "…LUMA-1234…erminals"},
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 36, "…LUMA-1234…adapt-to-narrow-terminals"},
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 50, "…LUMA-1234…ake-the-gauge-adapt-to-narrow-terminals"},
		{"feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", 55, "feat…LUMA-1234-make-the-gauge-adapt-to-narrow-terminals"},
		{"make-the-gauge-LUMA-1234", 16, "make-t…LUMA-1234"},
		{"claude/fix-render-deadline-a1b2c3d4e5", 19, "…eadline-a1b2c3d4e5"},
		{"claude/fix-render-deadline-a1b2c3d4e5", 36, "…aude/fix-render-deadline-a1b2c3d4e5"},
	}
	for _, tt := range tests {
		if got := cut(tt.name, tt.width, true); got != tt.want {
			t.Errorf("%q at %d: got %q, want %q", tt.name, tt.width, got, tt.want)
		}
	}
}

// TestCutEndOnlyGrows checks more room never keeps less of the end.
func TestCutEndOnlyGrows(t *testing.T) {
	t.Parallel()
	name := "feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals"
	prev := -1
	for width := 12; width < len(name); width++ {
		got := []rune(cut(name, width, true))
		kept := 0
		for kept < len(got) && got[len(got)-1-kept] != '…' {
			kept++
		}
		if kept < prev {
			t.Errorf("at %d the end shrank from %d to %d: %q", width, prev, kept, string(got))
		}
		prev = kept
	}
}
