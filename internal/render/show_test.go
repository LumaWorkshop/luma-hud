package render_test

import (
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// toy is a segment that shows text with the conditions given true, under
// the same three conditions as the usage windows': off_pace and
// wont_make_it ticked, before_reset not.
func toy(name, text string, isTrue ...string) segment.Segment {
	return segment.Segment{
		Name: name,
		Show: segment.Always,
		Conditions: []segment.Condition{
			{Name: "off_pace", Tag: segment.TagWarn, Ticked: true},
			{Name: "wont_make_it", Tag: segment.TagCritical, Ticked: true},
			{Name: "before_reset", Tag: segment.TagSituational},
		},
		ColorWhen: []string{segment.ColorWarn},
		Render: func(segment.Input) segment.Output {
			return segment.Output{Text: text, True: isTrue}
		},
	}
}

// drawn is what Resolve shows, as "name:class" for each shown segment, or
// "name" when it takes no class.
func drawn(t *testing.T, segs []segment.Segment, c config.Choices) string {
	t.Helper()
	shown, failures := render.Resolve(segs, c, segment.Input{})
	if len(failures) > 0 {
		t.Fatalf("failures: %v", failures)
	}
	var out []string
	for _, s := range shown {
		if s.Class == "" {
			out = append(out, s.Segment.Name)
			continue
		}
		out = append(out, s.Segment.Name+":"+s.Class)
	}
	return strings.Join(out, " ")
}

func set(name string, p config.Prefs) config.Choices {
	return config.Choices{Segments: map[string]config.Prefs{name: p}}
}

func TestShowing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		seg  segment.Segment
		c    config.Choices
		want string
	}{
		{"always shows", toy("usage.five_hour", "37%"), config.Choices{}, "usage.five_hour"},
		{"never hides", toy("usage.five_hour", "37%"), set("usage.five_hour", config.Prefs{Show: segment.Never}), ""},
		{"no text hides", toy("usage.five_hour", ""), config.Choices{}, ""},
		{"blank space shows", toy("usage.five_hour", "  "), config.Choices{}, "usage.five_hour"},
		{"auto, calm, hides", toy("usage.five_hour", "37%"), set("usage.five_hour", config.Prefs{Show: segment.Auto}), ""},
		{"auto, a ticked condition true, shows", toy("usage.five_hour", "52%", "off_pace"), set("usage.five_hour", config.Prefs{Show: segment.Auto}), "usage.five_hour:warn"},
		{"auto, an unticked condition true, hides", toy("usage.five_hour", "37%", "before_reset"), set("usage.five_hour", config.Prefs{Show: segment.Auto}), ""},
		{"auto, ticked by the person, shows", toy("usage.five_hour", "37%", "before_reset"), set("usage.five_hour", config.Prefs{Show: segment.Auto, ShowWhen: []string{"before_reset"}}), "usage.five_hour"},
		{"auto, nothing ticked, hides", toy("usage.five_hour", "52%", "off_pace"), set("usage.five_hour", config.Prefs{Show: segment.Auto, ShowWhen: []string{}}), ""},
		{"a condition it does not declare is ignored", toy("usage.five_hour", "37%", "made_up"), set("usage.five_hour", config.Prefs{Show: segment.Auto, ShowWhen: []string{"made_up"}}), ""},
		{"facet off hides", toy("usage.five_hour", "37%"), config.Choices{Disabled: map[string]bool{"usage": true}}, ""},
		{"another facet off does not", toy("usage.five_hour", "37%"), config.Choices{Disabled: map[string]bool{"git": true}}, "usage.five_hour"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := drawn(t, []segment.Segment{tt.seg}, tt.c); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequiredAlwaysShows(t *testing.T) {
	t.Parallel()
	s := toy("model.name", "Opus 4.5")
	s.Required = true
	c := config.Choices{
		Segments: map[string]config.Prefs{"model.name": {Show: segment.Never}},
		Disabled: map[string]bool{"model": true},
	}
	if got := drawn(t, []segment.Segment{s}, c); got != "model.name" {
		t.Errorf("got %q", got)
	}
}

func TestNotShownIsNeverCalled(t *testing.T) {
	t.Parallel()
	calls := 0
	s := toy("git.branch", "main")
	s.Render = func(segment.Input) segment.Output {
		calls++
		return segment.Output{Text: "main"}
	}
	for _, c := range []config.Choices{
		set("git.branch", config.Prefs{Show: segment.Never}),
		{Disabled: map[string]bool{"git": true}},
	} {
		drawn(t, []segment.Segment{s}, c)
	}
	if calls != 0 {
		t.Errorf("called %d times", calls)
	}
}

// TestShowsWith checks a segment shown only with another, as a label with
// its percent, whichever comes first in the segment group.
func TestShowsWith(t *testing.T) {
	t.Parallel()
	label := toy("usage.seven_day_label", "7d")
	label.With = "usage.seven_day"
	calm := toy("usage.seven_day", "40%")
	calm.Show = segment.Auto
	offPace := toy("usage.seven_day", "64%", "off_pace")
	offPace.Show = segment.Auto
	tests := []struct {
		name string
		segs []segment.Segment
		want string
	}{
		{"its value hidden", []segment.Segment{label, calm}, ""},
		{"its value shown", []segment.Segment{label, offPace}, "usage.seven_day_label usage.seven_day:warn"},
		{"its value first", []segment.Segment{offPace, label}, "usage.seven_day:warn usage.seven_day_label"},
		{"its value missing", []segment.Segment{label}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := drawn(t, tt.segs, config.Choices{}); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		isTrue    []string
		colorWhen []string
		want      string
	}{
		{"calm is plain", nil, []string{"warn"}, "usage.five_hour"},
		{"warn colors warn", []string{"off_pace"}, []string{"warn"}, "usage.five_hour:warn"},
		{"warn brings critical", []string{"wont_make_it"}, []string{"warn"}, "usage.five_hour:critical"},
		{"critical wins over warn", []string{"off_pace", "wont_make_it"}, []string{"warn"}, "usage.five_hour:critical"},
		{"critical alone skips warn", []string{"off_pace"}, []string{"critical"}, "usage.five_hour"},
		{"critical alone colors critical", []string{"wont_make_it"}, []string{"critical"}, "usage.five_hour:critical"},
		{"none never colors", []string{"wont_make_it"}, []string{}, "usage.five_hour"},
		{"situational never colors", []string{"before_reset"}, []string{"warn"}, "usage.five_hour"},
		{"unknown is not on the ladder", []string{"off_pace"}, []string{"unknown"}, "usage.five_hour"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := set("usage.five_hour", config.Prefs{ColorWhen: tt.colorWhen})
			if got := drawn(t, []segment.Segment{toy("usage.five_hour", "37%", tt.isTrue...)}, c); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestColorIgnoresTicking checks a segment shown for one condition is
// colored by another it was not shown for: showing and color are apart.
func TestColorIgnoresTicking(t *testing.T) {
	t.Parallel()
	s := toy("usage.five_hour", "52%", "before_reset", "off_pace")
	c := set("usage.five_hour", config.Prefs{Show: segment.Auto, ShowWhen: []string{"before_reset"}})
	if got := drawn(t, []segment.Segment{s}, c); got != "usage.five_hour:warn" {
		t.Errorf("got %q", got)
	}
}

func TestColorUnknown(t *testing.T) {
	t.Parallel()
	s := toy("model.name", "Unknown Model")
	s.Render = func(segment.Input) segment.Output { return segment.Output{Text: "Unknown Model", Unknown: true} }
	tests := []struct {
		colorWhen []string
		want      string
	}{
		{[]string{}, "model.name"},
		{[]string{"warn"}, "model.name"},
		{[]string{"unknown"}, "model.name:unknown"},
	}
	for _, tt := range tests {
		if got := drawn(t, []segment.Segment{s}, set("model.name", config.Prefs{ColorWhen: tt.colorWhen})); got != tt.want {
			t.Errorf("color_when %v: got %q, want %q", tt.colorWhen, got, tt.want)
		}
	}
}

func TestClassAs(t *testing.T) {
	t.Parallel()
	s := toy("git.commits_ahead", "6", "off_pace")
	s.Render = func(segment.Input) segment.Output {
		return segment.Output{Text: "6", True: []string{"off_pace"}, ClassAs: segment.ClassAdded}
	}
	if got := drawn(t, []segment.Segment{s}, config.Choices{}); got != "git.commits_ahead:added" {
		t.Errorf("got %q", got)
	}
}

// TestColorUnlessShown checks context's tokens, plain while the percent is
// shown and colored once it is set to never.
func TestColorUnlessShown(t *testing.T) {
	t.Parallel()
	percent := toy("context.percent", "85%", "wont_make_it")
	tokens := toy("context.tokens", "340K", "wont_make_it")
	tokens.ColorUnlessShown = []string{"context.percent"}
	segs := []segment.Segment{percent, tokens}
	if got := drawn(t, segs, config.Choices{}); got != "context.percent:critical context.tokens" {
		t.Errorf("percent shown: got %q", got)
	}
	if got := drawn(t, segs, set("context.percent", config.Prefs{Show: segment.Never})); got != "context.tokens:critical" {
		t.Errorf("percent never: got %q", got)
	}
}

func TestCrashHidesOnlyItself(t *testing.T) {
	t.Parallel()
	bad := toy("cost.session", "")
	bad.Render = func(segment.Input) segment.Output { panic("boom") }
	shown, failures := render.Resolve([]segment.Segment{bad, toy("git.branch", "main")}, config.Choices{}, segment.Input{})
	if len(failures) != 1 || !strings.Contains(failures[0].Error(), "cost.session") {
		t.Errorf("failures: %v", failures)
	}
	if len(shown) != 1 || shown[0].Segment.Name != "git.branch" {
		t.Errorf("shown: %v", shown)
	}
}

func TestFacet(t *testing.T) {
	t.Parallel()
	if got := (segment.Segment{Name: "git.commits_ahead_indicator"}).Facet(); got != "git" {
		t.Errorf("got %q", got)
	}
}
