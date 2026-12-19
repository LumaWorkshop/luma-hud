package render_test

import (
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// plainLine draws groups with no color and the separator |.
func plainLine(t *testing.T, groups []segment.Group, c config.Choices) string {
	t.Helper()
	got, failures := render.Line(groups, c, segment.Input{}, render.Options{Separator: "|"})
	if len(failures) > 0 {
		t.Fatalf("failures: %v", failures)
	}
	return got
}

// gitLike is a segment group joined as group.git_overview's: the mark
// attached, a space before the first count, nothing within the counts.
func gitLike(dirty, behind, ahead string) segment.Group {
	return segment.Group{
		Name: "group.git_overview",
		Segments: []segment.Segment{
			toy("git.branch", "main"),
			toy("git.dirty", dirty),
			toy("git.commits_behind_indicator", ifSet(behind, "⇣")),
			toy("git.commits_behind", behind),
			toy("git.commits_ahead_indicator", ifSet(ahead, "⇡")),
			toy("git.commits_ahead", ahead),
		},
		Joins: []segment.Join{
			{After: "git.branch", Before: "git.dirty", Text: ""},
			{After: "git.commits_behind_indicator", Before: "git.commits_behind", Text: ""},
			{After: "git.commits_behind", Before: "git.commits_ahead_indicator", Text: ""},
			{After: "git.commits_ahead_indicator", Before: "git.commits_ahead", Text: ""},
		},
	}
}

func ifSet(value, text string) string {
	if value == "" {
		return ""
	}
	return text
}

func TestJoins(t *testing.T) {
	t.Parallel()
	tests := []struct {
		dirty, behind, ahead string
		want                 string
	}{
		{"", "", "", "main"},
		{"*", "", "", "main*"},
		{"*", "1", "2", "main* ⇣1⇡2"},
		{"*", "", "2", "main* ⇡2"},
		{"", "1", "", "main ⇣1"},
	}
	for _, tt := range tests {
		if got := plainLine(t, []segment.Group{gitLike(tt.dirty, tt.behind, tt.ahead)}, config.Choices{}); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestSeparators(t *testing.T) {
	t.Parallel()
	model := segment.Group{Name: "group.model", Segments: []segment.Segment{toy("model.name", "Opus 4.5")}}
	context := segment.Group{Name: "group.context_overview", Segments: []segment.Segment{toy("context.percent", "42%")}, NoSeparatorAfter: []string{"group.model"}}
	usage := segment.Group{Name: "group.usage_overview", Segments: []segment.Segment{toy("usage.five_hour", "37%")}}
	groups := []segment.Group{model, context, usage}
	tests := []struct {
		name string
		c    config.Choices
		want string
	}{
		{"all shown", config.Choices{}, "Opus 4.5 42% | 37%"},
		{"context hidden: usage takes the separator", set("context.percent", config.Prefs{Show: segment.Never}), "Opus 4.5 | 37%"},
		{"model hidden: nothing before context", config.Choices{Disabled: map[string]bool{"model": true}}, "42% | 37%"},
		{"the last hidden", set("usage.five_hour", config.Prefs{Show: segment.Never}), "Opus 4.5 42%"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := plainLine(t, groups, tt.c); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestBlankSpaceHoldsItsPlace checks context before the first response:
// blank space, joins included, as wide as the first values that come.
func TestBlankSpaceHoldsItsPlace(t *testing.T) {
	t.Parallel()
	group := func(percent, tokens, window string) segment.Group {
		g := toy("context.gauge", "")
		g.Render = func(segment.Input) segment.Output {
			return segment.Output{Gauge: &segment.Gauge{Percent: 5, Cells: 8}}
		}
		return segment.Group{
			Name:     "group.context_overview",
			Segments: []segment.Segment{g, toy("context.percent", percent), toy("context.tokens", tokens), toy("context.window", window)},
			Joins:    []segment.Join{{After: "context.tokens", Before: "context.window", Text: "/"}},
		}
	}
	before := plainLine(t, []segment.Group{group("  ", "   ", "    ")}, config.Choices{})
	after := plainLine(t, []segment.Group{group("5%", "20K", "400K")}, config.Choices{})
	if after != "░░░░░░░░ 5% 20K/400K" {
		t.Errorf("after: got %q", after)
	}
	if before != "░░░░░░░░            " {
		t.Errorf("before: got %q", before)
	}
	if len([]rune(before)) != len([]rune(after)) {
		t.Errorf("widths differ: %d before, %d after", len([]rune(before)), len([]rune(after)))
	}
}

func TestStyle(t *testing.T) {
	t.Parallel()
	dim := toy("context.gauge", "")
	dim.Render = func(segment.Input) segment.Output {
		return segment.Output{Gauge: &segment.Gauge{Percent: 0, Cells: 4}, Emphasis: segment.Dim}
	}
	added := toy("git.commits_ahead", "")
	added.Render = func(segment.Input) segment.Output {
		return segment.Output{Text: "6", True: []string{"off_pace"}, ClassAs: segment.ClassAdded}
	}
	removed := toy("git.commits_behind", "")
	removed.Render = func(segment.Input) segment.Output {
		return segment.Output{Text: "2", True: []string{"off_pace"}, ClassAs: segment.ClassRemoved}
	}
	tests := []struct {
		name string
		seg  segment.Segment
		want string
	}{
		{"plain", toy("usage.five_hour", "37%"), "37%"},
		{"warn is amber", toy("usage.five_hour", "52%", "off_pace"), "\x1b[38;2;245;195;68m52%\x1b[0m"},
		{"critical is red", toy("usage.five_hour", "61%", "wont_make_it"), "\x1b[31m61%\x1b[0m"},
		{"added is green", added, "\x1b[32m6\x1b[0m"},
		{"removed is red", removed, "\x1b[31m2\x1b[0m"},
		{"dim", dim, "\x1b[2m░░░░\x1b[0m"},
		{"blank space takes no color", toy("usage.five_hour", "   ", "off_pace"), "   "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := segment.Group{Name: "group.test", Segments: []segment.Segment{tt.seg}}
			got, _ := render.Line([]segment.Group{g}, config.Choices{}, segment.Input{}, render.Options{Separator: "|", Color: true})
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			plain, _ := render.Line([]segment.Group{g}, config.Choices{}, segment.Input{}, render.Options{Separator: "|"})
			if strings.Contains(plain, "\x1b") {
				t.Errorf("no color, still styled: %q", plain)
			}
		})
	}
}

func TestStripsControlCharacters(t *testing.T) {
	t.Parallel()
	g := segment.Group{Name: "group.git_overview", Segments: []segment.Segment{toy("git.branch", "ma\x1b[31min\x07")}}
	if got := plainLine(t, []segment.Group{g}, config.Choices{}); got != "main" {
		t.Errorf("got %q", got)
	}
}

func TestGaugeRoundsDown(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		percent float64
		cells   int
		want    string
	}{
		{42, 8, "▓▓▓░░░░░"},
		{42, 5, "▓▓░░░"},
		{42, 10, "▓▓▓▓░░░░░░"},
		{99.9, 8, "▓▓▓▓▓▓▓░"},
		{100, 8, "▓▓▓▓▓▓▓▓"},
	} {
		s := toy("context.gauge", "")
		s.Render = func(segment.Input) segment.Output {
			return segment.Output{Gauge: &segment.Gauge{Percent: tt.percent, Cells: tt.cells}}
		}
		g := segment.Group{Name: "group.context_overview", Segments: []segment.Segment{s}}
		if got := plainLine(t, []segment.Group{g}, config.Choices{}); got != tt.want {
			t.Errorf("%v%% of %d: got %q, want %q", tt.percent, tt.cells, got, tt.want)
		}
	}
}

func TestStripsEscapesAndReordering(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"ma\x1b[1;31min":       "main",
		"\x1b]0;title\x07main": "main",
		"main\u202enigami":     "mainnigami",
		"feat/\u2066x\u2069-y": "feat/x-y",
		"日本語-ブランチ":             "日本語-ブランチ",
	} {
		g := segment.Group{Name: "group.git_overview", Segments: []segment.Segment{toy("git.branch", in)}}
		if got := plainLine(t, []segment.Group{g}, config.Choices{}); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
