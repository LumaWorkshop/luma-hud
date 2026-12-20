package render_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// variant is one mockup variant of a segment group's design: a snapshot,
// any settings changed, and the line it must draw, with no color, and the
// style class of each colored segment.
type variant struct {
	name    string
	snap    snapshot.Snapshot
	choices map[string]config.Prefs
	values  func(*segment.Settings)
	git     collect.Git
	off     []string       // facets turned off
	from    map[string]int // starts_from_line, by segment group
	newLine []string       // segment groups set to starts_new_line
	// resolved, when set, replaces the defaults and the fields above: the
	// settings as luma-hud resolves them, such as for a preset by name.
	resolved *config.Settings
	view     segment.View // the view in effect, for the meta facet
	want     string
	classes  string // "segment:class ...", the colored ones only
}

// now is the time every variant is drawn at.
var now = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) //nolint:gochecknoglobals // a test's fixed clock

// window is a usage window with used percent used and elapsed percent of
// its length gone.
func window(used, elapsed float64, length time.Duration) *snapshot.Window {
	return &snapshot.Window{UsedPercent: used, ResetsAt: now.Add(time.Duration((100 - elapsed) / 100 * float64(length)))}
}

// session is a snapshot as the designs draw it: Opus 4.5 at high effort, a
// 1M model with the 400K auto-compact window, tokens and their share.
func session(tokens int, percent float64) snapshot.Snapshot {
	return snapshot.Snapshot{
		Model: "Opus 4.5", ModelKey: "claude-opus-4-5", Effort: "high",
		Context: snapshot.Context{Known: true, Tokens: tokens, UsedPercent: percent, WindowSize: 1_000_000},
	}
}

// draw draws a variant: the segment groups with the default settings, and
// the variant's changes over them.
func draw(t *testing.T, v variant) (string, string) {
	t.Helper()
	d := config.Defaults()
	set := d.Segments
	if v.values != nil {
		v.values(&set)
	}
	c := config.Choices{Segments: map[string]config.Prefs{}, Disabled: map[string]bool{}}
	for _, f := range v.off {
		c.Disabled[f] = true
	}
	for name, p := range d.Choices.Segments {
		c.Segments[name] = p
	}
	for name, p := range v.choices {
		merged := c.Segments[name]
		if p.Show != "" {
			merged.Show = p.Show
		}
		if p.ShowWhen != nil {
			merged.ShowWhen = p.ShowWhen
		}
		if p.ColorWhen != nil {
			merged.ColorWhen = p.ColorWhen
		}
		c.Segments[name] = merged
	}
	groups := segment.Groups(set)
	in := segment.Input{Snapshot: v.snap, View: v.view, Values: collect.Values{
		Now:            now,
		Git:            v.git,
		Compaction:     collect.CompactionOf(v.snap.Context, 0),
		FiveHourWindow: collect.WindowPace(v.snap.FiveHour, collect.FiveHourLength, now, collect.PaceCurve(), collect.Nudge{}),
		SevenDayWindow: collect.WindowPace(v.snap.SevenDay, collect.SevenDayLength, now, collect.PaceCurve(), collect.Nudge{}),
	}}
	line, failures := render.Line(groups, c, in, render.Options{Separator: "|"})
	if len(failures) > 0 {
		t.Fatalf("failures: %v", failures)
	}
	var colored []string
	for _, g := range groups {
		shown, _ := render.Resolve(g.Segments, c, in)
		for _, s := range shown {
			if s.Class != "" {
				colored = append(colored, s.Segment.Name+":"+s.Class)
			}
		}
	}
	return line, strings.Join(colored, " ")
}

func checkVariants(t *testing.T, variants []variant) {
	t.Helper()
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			t.Parallel()
			line, classes := draw(t, v)
			if line != v.want {
				t.Errorf("got  %q\nwant %q", line, v.want)
			}
			if classes != v.classes {
				t.Errorf("colored %q, want %q", classes, v.classes)
			}
		})
	}
}

// never sets segments to never.
func never(names ...string) map[string]config.Prefs {
	m := map[string]config.Prefs{}
	for _, n := range names {
		m[n] = config.Prefs{Show: segment.Never}
	}
	return m
}

// TestModelVariants is every variant of group.model's design.
func TestModelVariants(t *testing.T) {
	t.Parallel()
	model := func(name, key, effort string) snapshot.Snapshot {
		return snapshot.Snapshot{Model: name, ModelKey: key, Effort: effort}
	}
	auto := map[string]config.Prefs{"model.effort": {Show: segment.Auto}}
	hideContext := never("context.gauge", "context.percent", "context.tokens")
	with := func(a, b map[string]config.Prefs) map[string]config.Prefs {
		m := map[string]config.Prefs{}
		for k, v := range a {
			m[k] = v
		}
		for k, v := range b {
			m[k] = v
		}
		return m
	}
	checkVariants(t, []variant{
		{name: "standard look", snap: model("Opus 4.5", "claude-opus-4-5", "high"), choices: hideContext, want: "Opus 4.5 (high)"},
		{name: "effort unknown", snap: model("Opus 4.5", "claude-opus-4-5", ""), choices: hideContext, want: "Opus 4.5"},
		{name: "effort set to never", snap: model("Opus 4.5", "claude-opus-4-5", "high"),
			choices: with(hideContext, never("model.effort")), want: "Opus 4.5"},
		{name: "auto, Opus at high", snap: model("Opus 4.5", "claude-opus-4-5", "high"), choices: with(hideContext, auto), want: "Opus 4.5"},
		{name: "auto, Opus at xhigh", snap: model("Opus 4.5", "claude-opus-4-5", "xhigh"), choices: with(hideContext, auto), want: "Opus 4.5 (xhigh)"},
		{name: "auto, Haiku at xhigh", snap: model("Haiku 4.5", "claude-haiku-4-5", "xhigh"), choices: with(hideContext, auto), want: "Haiku 4.5"},
		{name: "auto, Haiku at max", snap: model("Haiku 4.5", "claude-haiku-4-5", "max"), choices: with(hideContext, auto), want: "Haiku 4.5 (max)"},
		{name: "version not in the display name", snap: model("", "claude-opus-4-5", ""), choices: hideContext, want: "Opus 4.5"},
		{name: "model unknown", snap: model("", "", ""), choices: hideContext, want: "Unknown Model"},
		{name: "model unknown, effort known", snap: model("", "", "high"), choices: hideContext, want: "Unknown Model (high)"},
		{name: "model unknown, colored when asked", snap: model("", "", ""),
			choices: with(hideContext, map[string]config.Prefs{"model.name": {ColorWhen: []string{"unknown"}}}),
			want:    "Unknown Model", classes: "model.name:unknown"},
		{name: "longest likely", snap: model("Sonnet 4.5", "claude-sonnet-4-5", "medium"), choices: hideContext, want: "Sonnet 4.5 (medium)"},
	})
}

// TestContextVariants is every variant of group.context_overview's design,
// after group.model as it is drawn.
func TestContextVariants(t *testing.T) {
	t.Parallel()
	allAuto := map[string]config.Prefs{}
	minimal := map[string]config.Prefs{"model.effort": {Show: segment.Auto, ShowWhen: []string{}}}
	for _, n := range []string{"context.gauge", "context.percent", "context.tokens", "context.window"} {
		allAuto[n] = config.Prefs{Show: segment.Auto}
		minimal[n] = config.Prefs{Show: segment.Auto, ShowWhen: []string{"compaction_close"}}
	}
	twoMillion := func(tokens int, percent float64) snapshot.Snapshot {
		s := session(tokens, percent)
		s.Context.WindowSize = 2_000_000
		return s
	}
	gaugeColor := map[string]config.Prefs{"context.gauge": {ColorWhen: []string{"critical"}}}
	withPercent := map[string]config.Prefs{"context.percent": {Show: segment.Always}}
	percentAlone := never("context.gauge", "context.tokens")
	percentAlone["context.percent"] = config.Prefs{Show: segment.Always}
	gaugeAlone := never("context.percent", "context.tokens")
	gaugeAloneColored := never("context.percent", "context.tokens")
	gaugeAloneColored["context.gauge"] = config.Prefs{ColorWhen: []string{"critical"}}
	cells := func(n int) func(*segment.Settings) { return func(s *segment.Settings) { s.GaugeCells = n } }
	checkVariants(t, []variant{
		{name: "standard look", snap: session(168_000, 42), want: "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K"},
		{name: "calm, on a 1M auto-compact window", snap: session(150_000, 15), want: "Opus 4.5 (high) ▓░░░░░░░ 150K/1.0M"},
		{name: "past a million, just under", snap: twoMillion(999_000, 49), want: "Opus 4.5 (high) ▓▓▓░░░░░ 999K/2.0M"},
		{name: "past a million", snap: twoMillion(1_300_000, 65), want: "Opus 4.5 (high) ▓▓▓▓▓░░░ 1.3M/2.0M"},
		{name: "compaction coming", snap: session(290_000, 72), want: "Opus 4.5 (high) ▓▓▓▓▓░░░ 290K/400K",
			classes: "context.tokens:warn"},
		{name: "compaction close", snap: session(340_000, 85), want: "Opus 4.5 (high) ▓▓▓▓▓▓░░ 340K/400K",
			classes: "context.tokens:critical"},
		{name: "fewer numbers, no window", snap: session(168_000, 42), choices: never("context.window"),
			want: "Opus 4.5 (high) ▓▓▓░░░░░ 168K"},
		{name: "fewer numbers, no tokens", snap: session(168_000, 42), choices: never("context.window", "context.tokens"),
			want: "Opus 4.5 (high) ▓▓▓░░░░░"},
		{name: "tokens alone, with the gauge", snap: session(340_000, 85), choices: never("context.percent"),
			want: "Opus 4.5 (high) ▓▓▓▓▓▓░░ 340K/400K", classes: "context.tokens:critical"},
		{name: "tokens alone", snap: session(340_000, 85), choices: never("context.percent", "context.gauge"),
			want: "Opus 4.5 (high) 340K/400K", classes: "context.tokens:critical"},
		{name: "gauge alone", snap: session(340_000, 85), choices: gaugeAlone, want: "Opus 4.5 (high) ▓▓▓▓▓▓░░"},
		{name: "color on the gauge", snap: session(340_000, 85), choices: gaugeColor,
			want: "Opus 4.5 (high) ▓▓▓▓▓▓░░ 340K/400K", classes: "context.gauge:critical context.tokens:critical"},
		{name: "color on the gauge, alone", snap: session(340_000, 85), choices: gaugeAloneColored,
			want: "Opus 4.5 (high) ▓▓▓▓▓▓░░", classes: "context.gauge:critical"},
		{name: "before the first response", snap: snapshot.Snapshot{Model: "Opus 4.5", ModelKey: "claude-opus-4-5", Effort: "high"},
			want: "Opus 4.5 (high) ░░░░░░░░         "},
		{name: "the first response", snap: session(20_000, 5), want: "Opus 4.5 (high) ░░░░░░░░ 20K/400K"},
		{name: "set to auto, calm", snap: session(168_000, 42), choices: allAuto, want: "Opus 4.5 (high)"},
		{name: "set to auto, compaction coming", snap: session(290_000, 72), choices: allAuto,
			want: "Opus 4.5 (high) ▓▓▓▓▓░░░ 72% 290K/400K", classes: "context.percent:warn"},
		{name: "with the percent", snap: session(168_000, 42), choices: withPercent, want: "Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K"},
		{name: "with the percent, compaction close", snap: session(340_000, 85), choices: withPercent,
			want: "Opus 4.5 (high) ▓▓▓▓▓▓░░ 85% 340K/400K", classes: "context.percent:critical"},
		{name: "the percent alone", snap: session(290_000, 72), choices: percentAlone,
			want: "Opus 4.5 (high) 72%", classes: "context.percent:warn"},
		{name: "set to auto, calm, only compaction close ticked", snap: session(290_000, 72), choices: minimal, want: "Opus 4.5"},
		{name: "five cells", snap: session(168_000, 42), values: cells(5), want: "Opus 4.5 (high) ▓▓░░░ 168K/400K"},
		{name: "ten cells", snap: session(168_000, 42), values: cells(10), want: "Opus 4.5 (high) ▓▓▓▓░░░░░░ 168K/400K"},
		{name: "longest likely", snap: session(1_000_000, 100), values: cells(10),
			want: "Opus 4.5 (high) ▓▓▓▓▓▓▓▓▓▓ 1.0M/1.0M", classes: "context.tokens:critical"},
	})
}

// TestContextWidths checks the widths in group.context_overview's design,
// the segment group alone.
func TestContextWidths(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		snap  snapshot.Snapshot
		width int
	}{
		{session(168_000, 42), 18},
		{session(150_000, 15), 18},
		{snapshot.Snapshot{Model: "Opus 4.5"}, 17},
		{session(20_000, 5), 17},
	} {
		line, _ := draw(t, variant{snap: tt.snap})
		group := strings.TrimPrefix(strings.TrimPrefix(line, "Opus 4.5 (high) "), "Opus 4.5 ")
		if got := len([]rune(group)); got != tt.width {
			t.Errorf("%q: %d columns, want %d", group, got, tt.width)
		}
	}
}

func TestTokens(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]string{
		0: "0K", 999: "0K", 20_000: "20K", 168_999: "168K", 999_999: "999K",
		1_000_000: "1.0M", 1_099_999: "1.0M", 1_300_000: "1.3M", 2_000_000: "2.0M",
	} {
		if got := segment.Tokens(n); got != want {
			t.Errorf("%s: got %s, want %s", fmt.Sprint(n), got, want)
		}
	}
}

// usageOnly hides model and context, to draw a usage or cost variant
// alone, as its design shows it.
func usageOnly(extra map[string]config.Prefs) map[string]config.Prefs {
	m := never("model.effort", "context.gauge", "context.percent", "context.tokens")
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// subscription is a snapshot with the usage windows given, and no model
// name to draw: model.name is required, so each line starts with it.
func subscription(five, seven *snapshot.Window) snapshot.Snapshot {
	return snapshot.Snapshot{Model: "Opus 4.5", FiveHour: five, SevenDay: seven, UsageWindows: five != nil || seven != nil}
}

// TestUsageVariants is every variant of group.usage_overview's design.
func TestUsageVariants(t *testing.T) {
	t.Parallel()
	calmWeek := window(20, 50, collect.SevenDayLength)
	checkVariants(t, []variant{
		{name: "on pace", snap: subscription(window(37, 40, collect.FiveHourLength), calmWeek), choices: usageOnly(nil), want: "Opus 4.5 | 5h 37%"},
		{name: "off pace", snap: subscription(window(52, 46, collect.FiveHourLength), calmWeek), choices: usageOnly(nil),
			want: "Opus 4.5 | 5h 52%", classes: "usage.five_hour:warn"},
		{name: "won't make it", snap: subscription(window(61, 40, collect.FiveHourLength), calmWeek), choices: usageOnly(nil),
			want: "Opus 4.5 | 5h 61%", classes: "usage.five_hour:critical"},
		{name: "won't make it, used up", snap: subscription(window(100, 90, collect.FiveHourLength), calmWeek), choices: usageOnly(nil),
			want: "Opus 4.5 | 5h 100%", classes: "usage.five_hour:critical"},
		{name: "a burst", snap: subscription(window(12, 3, collect.FiveHourLength), calmWeek), choices: usageOnly(nil), want: "Opus 4.5 | 5h 12%"},
		{name: "the seven-day window, off pace", snap: subscription(window(37, 40, collect.FiveHourLength), window(55, 50, collect.SevenDayLength)),
			choices: usageOnly(nil), want: "Opus 4.5 | 5h 37% 7d 55%", classes: "usage.seven_day:warn"},
		{name: "the five-hour window resetting", snap: subscription(nil, calmWeek), choices: usageOnly(nil), want: "Opus 4.5"},
		{name: "an API-key account", snap: snapshot.Snapshot{Model: "Opus 4.5"}, choices: usageOnly(nil), want: "Opus 4.5"},
		{name: "longest likely", snap: subscription(window(100, 90, collect.FiveHourLength), window(100, 90, collect.SevenDayLength)),
			choices: usageOnly(nil), want: "Opus 4.5 | 5h 100% 7d 100%", classes: "usage.five_hour:critical usage.seven_day:critical"},
		{name: "auto near a reset, used up: shown for the reset, and red", snap: subscription(window(100, 98, collect.FiveHourLength), calmWeek),
			choices: usageOnly(map[string]config.Prefs{"usage.five_hour": {Show: segment.Auto, ShowWhen: []string{"before_reset"}}}),
			want:    "Opus 4.5 | 5h 100%", classes: "usage.five_hour:critical"},
		{name: "auto near a reset", snap: subscription(window(70, 97, collect.FiveHourLength), calmWeek),
			choices: usageOnly(map[string]config.Prefs{"usage.five_hour": {Show: segment.Auto, ShowWhen: []string{"before_reset"}}}),
			want:    "Opus 4.5 | 5h 70%"},
		{name: "auto, far from a reset", snap: subscription(window(37, 40, collect.FiveHourLength), calmWeek),
			choices: usageOnly(map[string]config.Prefs{"usage.five_hour": {Show: segment.Auto, ShowWhen: []string{"before_reset"}}}),
			want:    "Opus 4.5"},
	})
}

// TestCostVariants is every variant of group.cost_overview's design.
func TestCostVariants(t *testing.T) {
	t.Parallel()
	billed := func(usd float64) snapshot.Snapshot {
		return snapshot.Snapshot{Model: "Opus 4.5", Cost: &snapshot.Cost{USD: usd}}
	}
	auto := usageOnly(map[string]config.Prefs{"cost.session": {Show: segment.Auto}})
	checkVariants(t, []variant{
		{name: "an API-key account", snap: billed(1.84), choices: usageOnly(nil), want: "Opus 4.5 | $1.84"},
		{name: "spending too much", snap: billed(3.40), choices: usageOnly(nil), want: "Opus 4.5 | $3.40", classes: "cost.session:warn"},
		{name: "spending far too much", snap: billed(8.75), choices: usageOnly(nil), want: "Opus 4.5 | $8.75", classes: "cost.session:critical"},
		{name: "set to auto, calm", snap: billed(1.84), choices: auto, want: "Opus 4.5"},
		{name: "set to auto, spending too much", snap: billed(3.40), choices: auto, want: "Opus 4.5 | $3.40", classes: "cost.session:warn"},
		{name: "a subscription", snap: func() snapshot.Snapshot {
			s := subscription(window(37, 40, collect.FiveHourLength), nil)
			s.Cost = &snapshot.Cost{USD: 1.84}
			return s
		}(), choices: usageOnly(nil), want: "Opus 4.5 | 5h 37%"},
		{name: "before the first response", snap: billed(0), choices: usageOnly(nil), want: "Opus 4.5"},
		{name: "large amounts", snap: billed(1234.56), choices: usageOnly(nil), want: "Opus 4.5 | $1234.56", classes: "cost.session:critical"},
		{name: "large amounts, past $10,000", snap: billed(12345.67), choices: usageOnly(nil), want: "Opus 4.5 | $12,345.67", classes: "cost.session:critical"},
	})
}

func TestDollars(t *testing.T) {
	t.Parallel()
	for cents, want := range map[int64]string{
		1: "$0.01", 184: "$1.84", 123456: "$1234.56", 999999: "$9999.99",
		1000000: "$10,000.00", 1234567: "$12,345.67", 123456789: "$1,234,567.89",
	} {
		if got := segment.Dollars(cents); got != want {
			t.Errorf("%d: got %s, want %s", cents, got, want)
		}
	}
}

// TestGitVariants is every variant of group.git_overview's design but
// shrinking, which fitting does.
func TestGitVariants(t *testing.T) {
	t.Parallel()
	repo := func(dirty collect.Dirtiness, behind, ahead int) collect.Git {
		return collect.Git{Known: true, Branch: "main", Dirty: dirty, Upstream: true, Behind: behind, Ahead: ahead}
	}
	gitOnly := func(extra map[string]config.Prefs) map[string]config.Prefs { return usageOnly(extra) }
	label := gitOnly(map[string]config.Prefs{"git.label": {Show: segment.Always}})
	style := func(s string) func(*segment.Settings) { return func(set *segment.Settings) { set.GitLabelStyle = s } }
	m := snapshot.Snapshot{Model: "Opus 4.5"}
	checkVariants(t, []variant{
		{name: "standard look", snap: m, git: repo(collect.Clean, 0, 0), choices: gitOnly(nil), want: "Opus 4.5 | main"},
		{name: "with the label, nerd", snap: m, git: repo(collect.Dirty, 1, 2), choices: label,
			want: "Opus 4.5 | \ue725 main* ⇣1⇡2", classes: "git.commits_behind_indicator:warn"},
		{name: "with the label, symbol", snap: m, git: repo(collect.Dirty, 1, 2), choices: label, values: style("symbol"),
			want: "Opus 4.5 | ⎇ main* ⇣1⇡2", classes: "git.commits_behind_indicator:warn"},
		{name: "with the label, text", snap: m, git: repo(collect.Dirty, 1, 2), choices: label, values: style("text"),
			want: "Opus 4.5 | git:main* ⇣1⇡2", classes: "git.commits_behind_indicator:warn"},
		{name: "uncommitted changes", snap: m, git: repo(collect.Dirty, 0, 0), choices: gitOnly(nil), want: "Opus 4.5 | main*"},
		{name: "behind and ahead", snap: m, git: repo(collect.Dirty, 1, 2), choices: gitOnly(nil),
			want: "Opus 4.5 | main* ⇣1⇡2", classes: "git.commits_behind_indicator:warn"},
		{name: "ahead, not yet pushed", snap: m, git: repo(collect.Dirty, 0, 2), choices: gitOnly(nil), want: "Opus 4.5 | main* ⇡2"},
		{name: "behind, after a fetch", snap: m, git: repo(collect.Clean, 1, 0), choices: gitOnly(nil),
			want: "Opus 4.5 | main ⇣1", classes: "git.commits_behind_indicator:warn"},
		{name: "ahead past the threshold", snap: m, git: repo(collect.Clean, 0, 6), choices: gitOnly(nil),
			want: "Opus 4.5 | main ⇡6", classes: "git.commits_ahead_indicator:warn"},
		{name: "even with upstream", snap: m, git: repo(collect.Clean, 0, 0), choices: gitOnly(nil), want: "Opus 4.5 | main"},
		{name: "no upstream", snap: m, git: collect.Git{Known: true, Branch: "main", Dirty: collect.Clean}, choices: gitOnly(nil), want: "Opus 4.5 | main"},
		{name: "colored like a diff", snap: m, git: repo(collect.Clean, 2, 6), choices: gitOnly(nil),
			values: func(s *segment.Settings) { s.GitBehindColorAs, s.GitAheadColorAs = "removed", "added" },
			want:   "Opus 4.5 | main ⇣2⇡6", classes: "git.commits_behind_indicator:removed git.commits_ahead_indicator:added"},
		{name: "the count colored too", snap: m, git: repo(collect.Clean, 2, 0),
			choices: gitOnly(map[string]config.Prefs{"git.commits_behind": {ColorWhen: []string{"warn"}}}),
			want:    "Opus 4.5 | main ⇣2", classes: "git.commits_behind_indicator:warn git.commits_behind:warn"},
		{name: "git too slow for the mark", snap: m, git: collect.Git{Known: true, Branch: "main", Dirty: collect.DirtyUnknown}, choices: gitOnly(nil),
			want: "Opus 4.5 | main?"},
		{name: "detached at a tag", snap: m, git: collect.Git{Known: true, Detached: true, Tag: "v0.1.5", Commit: "a1b2c3d", Dirty: collect.Clean},
			choices: gitOnly(nil), want: "Opus 4.5 | v0.1.5 (detached)"},
		{name: "detached, no tag", snap: m, git: collect.Git{Known: true, Detached: true, Commit: "a1b2c3d", Dirty: collect.Clean},
			choices: gitOnly(nil), want: "Opus 4.5 | a1b2c3d (detached)"},
		{name: "detached, with changes", snap: m, git: collect.Git{Known: true, Detached: true, Commit: "a1b2c3d", Dirty: collect.Dirty},
			choices: gitOnly(nil), want: "Opus 4.5 | a1b2c3d* (detached)"},
		{name: "outside a repository", snap: m, choices: gitOnly(nil), want: "Opus 4.5"},
		{name: "git off", snap: m, git: repo(collect.Dirty, 1, 2), choices: gitOnly(nil), off: []string{"git"}, want: "Opus 4.5"},
	})
}

// composed draws a variant fitted to a terminal columns wide, with a
// preferred line max, and returns its lines.
func composed(t *testing.T, v variant, columns, most int) []string {
	t.Helper()
	if v.resolved != nil {
		return composeWith(t, v, v.resolved.Segments, v.resolved.Choices, columns, most)
	}
	d := config.Defaults()
	set := d.Segments
	if v.values != nil {
		v.values(&set)
	}
	c := config.Choices{Segments: map[string]config.Prefs{}, Disabled: map[string]bool{}, StartsFromLine: v.from, StartsNewLine: map[string]bool{}}
	for g, on := range d.Choices.StartsNewLine {
		c.StartsNewLine[g] = on
	}
	for _, g := range v.newLine {
		c.StartsNewLine[g] = true
	}
	for name, p := range d.Choices.Segments {
		c.Segments[name] = p
	}
	for _, f := range v.off {
		c.Disabled[f] = true
	}
	for name, p := range v.choices {
		merged := c.Segments[name]
		if p.Show != "" {
			merged.Show = p.Show
		}
		if p.ShowWhen != nil {
			merged.ShowWhen = p.ShowWhen
		}
		if p.ColorWhen != nil {
			merged.ColorWhen = p.ColorWhen
		}
		c.Segments[name] = merged
	}
	return composeWith(t, v, set, c, columns, most)
}

// composeWith draws a variant's session with settings and choices given.
func composeWith(t *testing.T, v variant, set segment.Settings, c config.Choices, columns, most int) []string {
	t.Helper()
	in := segment.Input{Snapshot: v.snap, View: v.view, Values: collect.Values{
		Now:            now,
		Git:            v.git,
		Compaction:     collect.CompactionOf(v.snap.Context, 0),
		FiveHourWindow: collect.WindowPace(v.snap.FiveHour, collect.FiveHourLength, now, collect.PaceCurve(), collect.Nudge{}),
		SevenDayWindow: collect.WindowPace(v.snap.SevenDay, collect.SevenDayLength, now, collect.PaceCurve(), collect.Nudge{}),
	}}
	lines, failures := render.Compose(segment.Groups(set), c, in, render.Options{Separator: "|", Columns: columns, PreferredLineMax: most})
	if len(failures) > 0 {
		t.Fatalf("failures: %v", failures)
	}
	return lines
}

func branch(name string, detached bool) collect.Git {
	g := collect.Git{Known: true, Branch: name, Dirty: collect.Dirty}
	if detached {
		g = collect.Git{Known: true, Detached: true, Tag: name, Commit: "a1b2c3d", Dirty: collect.Clean}
	}
	return g
}

// TestGitShrinking is group.git_overview's shrinking variants: the room is
// what the line leaves after "Opus 4.5 | ", 11 columns, and the harness's 4.
func TestGitShrinking(t *testing.T) {
	t.Parallel()
	m := snapshot.Snapshot{Model: "Opus 4.5"}
	long := "feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals"
	tests := []struct {
		name string
		git  collect.Git
		room int
		want string
	}{
		{"a long branch, shrunk", branch("claude/fix-render-deadline-a1b2c3d4e5", false), 37, "…aude/fix-render-deadline-a1b2c3d4e5*"},
		{"a long branch with a ticket key, shrunk", branch(long, false), 37, "…LUMA-1234…adapt-to-narrow-terminals*"},
		{"very little room", branch(long, false), 17, "…LUMA-1234…inals*"},
		{"detached, little room", branch("v0.1.5", true), 6, "v0.1.5"},
		{"detached, room for it", branch("v0.1.5", true), 17, "v0.1.5 (detached)"},
		{"longest likely, at the cap however wide", branch(long, false), 200, "…LUMA-1234…ake-the-gauge-adapt-to-narrow-terminals*"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lines := composed(t, variant{snap: m, git: tt.git, choices: usageOnly(nil)}, tt.room+11+render.Margin, 1)
			if want := []string{"Opus 4.5 | " + tt.want}; strings.Join(lines, "\n") != strings.Join(want, "\n") {
				t.Errorf("got  %q\nwant %q", lines, want)
			}
		})
	}
}

// full is a session with every segment group the designs show by default
// on a subscription, and a long branch.
func full() variant {
	s := session(168_000, 42)
	s.FiveHour = window(37, 40, collect.FiveHourLength)
	s.UsageWindows = true
	return variant{snap: s, git: branch("feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals", false)}
}

// TestFalling checks a segment group falls whole to the next line while
// within the preferred line max, and shrinks only at it (R38, R39).
func TestFalling(t *testing.T) {
	t.Parallel()
	first := "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37%"
	tests := []struct {
		name          string
		columns, most int
		want          []string
	}{
		{"two lines allowed: it falls whole, at its cap", 80, 2, []string{first, "…LUMA-1234…ake-the-gauge-adapt-to-narrow-terminals*"}},
		{"one line: it shrinks to the room left", 80, 1, []string{first + " | …LUMA-1234…o-narrow-terminals*"}},
		{"wide enough: one line", 160, 1, []string{first + " | …LUMA-1234…ake-the-gauge-adapt-to-narrow-terminals*"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := composed(t, full(), tt.columns, tt.most); strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

// TestTooNarrowForTheMax checks the composite goes past the preferred line
// max rather than lose a segment group (R40), and that a segment group
// with less than its smallest width hides rather than show a fragment.
func TestTooNarrowForTheMax(t *testing.T) {
	t.Parallel()
	got := composed(t, full(), 30, 1)
	// Context cannot fit beside the model, so it goes past the max; usage
	// backfills the gap it left.
	want := []string{"Opus 4.5 (high) | 5h 37%", "▓▓▓░░░░░ 168K/400K", "…LUMA-1234…rrow-terminals*"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// Below its smallest width, a segment group is printed whole for the
	// terminal to deal with, never hidden.
	if got := composed(t, variant{snap: snapshot.Snapshot{Model: "Opus 4.5"}, git: branch("feature/LUMA-1234-x-y-z", false), choices: usageOnly(nil)}, 12, 1); strings.Join(got, "\n") != "Opus 4.5\nfeature/LUMA-1234-x-y-z*" {
		t.Errorf("below 8 columns: got %q", got)
	}
}

// TestFitsEveryWidth is R2, R37 and R40's check: at 60, 80 and 120 columns,
// with one line preferred and two, no line passes the room, and every
// segment group shown at 120 is there, whole on one line.
func TestFitsEveryWidth(t *testing.T) {
	t.Parallel()
	wide := composed(t, full(), 120, 2)
	for _, columns := range []int{60, 80, 120} {
		for _, most := range []int{1, 2} {
			lines := composed(t, full(), columns, most)
			for _, l := range lines {
				if n := len([]rune(l)); n > columns-render.Margin {
					t.Errorf("%d columns, max %d: %d-column line %q", columns, most, n, l)
				}
			}
			all := strings.Join(lines, " | ")
			for _, part := range []string{"Opus 4.5 (high)", "168K/400K", "5h 37%", "LUMA-1234"} {
				if !strings.Contains(strings.Join(wide, " | "), part) || !strings.Contains(all, part) {
					t.Errorf("%d columns, max %d: %q lost from %q", columns, most, part, lines)
				}
			}
		}
	}
}

// inProject is a snapshot of a session started in dir, with no other
// segment group shown but the required model.
func inProject(dir string) snapshot.Snapshot {
	return snapshot.Snapshot{Model: "Opus 4.5", ProjectDir: dir}
}

// TestProjectVariants is every variant of group.project_overview's design.
func TestProjectVariants(t *testing.T) {
	t.Parallel()
	slash := func(s *segment.Settings) { s.ProjectTrailingSlash = true }
	long := "/work/luma-hud-worktree-refactor-the-renderer-a1b2c3"
	tests := []struct {
		name    string
		v       variant
		columns int
		want    string
	}{
		{"standard look", variant{snap: inProject("/work/luma-hud"), choices: usageOnly(nil)}, 120, "Opus 4.5 | luma-hud"},
		{"with Git, joined by a space", variant{snap: inProject("/work/luma-hud"), git: repo(collect.Dirty, 1, 2), choices: usageOnly(nil)}, 120,
			"Opus 4.5 | luma-hud main* ⇣1⇡2"},
		{"with a slash", variant{snap: inProject("/work/luma-hud"), git: repo(collect.Dirty, 1, 2), choices: usageOnly(nil), values: slash}, 120,
			"Opus 4.5 | luma-hud/ main* ⇣1⇡2"},
		{"a path written with a slash at its end", variant{snap: inProject("/work/luma-hud/"), choices: usageOnly(nil)}, 120, "Opus 4.5 | luma-hud"},
		{"in a worktree", variant{snap: inProject("/work/luma-hud-agent-a"), git: collect.Git{Known: true, Branch: "agent-a", Dirty: collect.Dirty}, choices: usageOnly(nil)}, 120,
			"Opus 4.5 | luma-hud-agent-a agent-a*"},
		{"a long folder name, at its cap", variant{snap: inProject(long), choices: usageOnly(nil)}, 120, "Opus 4.5 | …tor-the-renderer-a1b2c3"},
		{"no project folder", variant{snap: inProject(""), choices: usageOnly(nil)}, 120, "Opus 4.5"},
		{"Git alone, after anything else, takes the separator", variant{snap: inProject(""), git: repo(collect.Clean, 0, 0), choices: usageOnly(nil)}, 120,
			"Opus 4.5 | main"},
		{"off with its facet", variant{snap: inProject("/work/luma-hud"), git: repo(collect.Clean, 0, 0), choices: usageOnly(nil), off: []string{"project"}}, 120,
			"Opus 4.5 | main"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := strings.Join(composed(t, tt.v, tt.columns, 1), "\n"); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func repo(dirty collect.Dirtiness, behind, ahead int) collect.Git {
	return collect.Git{Known: true, Branch: "main", Dirty: dirty, Upstream: true, Behind: behind, Ahead: ahead}
}

// TestStartsFromLine checks a segment group is never placed or backfilled
// above the line it starts from, and that no empty line is printed.
func TestStartsFromLine(t *testing.T) {
	t.Parallel()
	s := session(168_000, 42)
	s.ProjectDir = "/work/luma-hud"
	two := map[string]int{"group.project_overview": 2, "group.git_overview": 2}
	tests := []struct {
		name    string
		from    map[string]int
		columns int
		most    int
		want    string
	}{
		{"by default, all on line 1", nil, 120, 1, "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | luma-hud main"},
		{"project and Git from line 2, however wide", two, 200, 1, "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K\nluma-hud main"},
		{"Git alone from line 3: no empty line 2", map[string]int{"group.git_overview": 3}, 200, 1, "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | luma-hud\nmain"},
		// Context does not backfill, so it follows the model down; the
		// project and Git backfill line 1.
		{"the model can be sent down too", map[string]int{"group.model": 2}, 200, 1, "luma-hud main\nOpus 4.5 (high) ▓▓▓░░░░░ 168K/400K"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			v := variant{snap: s, git: repo(collect.Clean, 0, 0), from: tt.from}
			if got := strings.Join(composed(t, v, tt.columns, tt.most), "\n"); got != tt.want {
				t.Errorf("got\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// TestStartsNewLine checks a segment group set to starts_new_line always
// begins a line of its own, after however many lines come before it.
func TestStartsNewLine(t *testing.T) {
	t.Parallel()
	s := session(168_000, 42)
	s.ProjectDir = "/work/luma-hud"
	tests := []struct {
		name    string
		from    map[string]int
		newLine []string
		want    string
	}{
		{"one line becomes two", nil, []string{"group.git_overview"}, "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | luma-hud\nmain"},
		{"after two lines, the third", map[string]int{"group.project_overview": 2}, []string{"group.git_overview"}, "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K\nluma-hud\nmain"},
		// It places only itself: the project and Git, which backfill, still
		// move up into the room left on line 1.
		{"later segment groups still backfill", nil, []string{"group.context_overview"}, "Opus 4.5 (high) | luma-hud main\n▓▓▓░░░░░ 168K/400K"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			v := variant{snap: s, git: repo(collect.Clean, 0, 0), from: tt.from, newLine: tt.newLine}
			if got := strings.Join(composed(t, v, 200, 1), "\n"); got != tt.want {
				t.Errorf("got\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// presetSession is the presets' mockups' session: Opus 4.5 at high effort,
// a subscription on pace with the week calm, in a folder called luma-hud.
func presetSession(tokens int, percent, fiveHour, fiveElapsed float64) snapshot.Snapshot {
	s := session(tokens, percent)
	s.ProjectDir = "/work/luma-hud"
	s.FiveHour = window(fiveHour, fiveElapsed, collect.FiveHourLength)
	s.SevenDay = window(20, 50, collect.SevenDayLength)
	s.UsageWindows = true
	return s
}

// TestMetaOverview is docs/design/segment-groups/meta_overview/design.md's
// variants: the view in effect on a line of its own, turned on.
func TestMetaOverview(t *testing.T) {
	t.Parallel()
	s := presetSession(168_000, 42, 37, 40)
	on := map[string]config.Prefs{"meta.view": {Show: segment.Always}}
	auto := map[string]config.Prefs{"meta.view": {Show: segment.Auto, ShowWhen: []string{"unsaved_changes"}}}
	line1 := "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main"
	tests := []struct {
		name    string
		choices map[string]config.Prefs
		view    segment.View
		want    string
	}{
		{"off, the default", nil, segment.View{Name: "reviewing"}, line1},
		{"standard look", on, segment.View{Name: "reviewing"}, line1 + "\nview: reviewing"},
		{"unsaved changes", on, segment.View{Name: "reviewing", Unsaved: true}, line1 + "\nview: reviewing*"},
		{"on a preset", on, segment.View{Name: "balanced"}, line1 + "\nview: balanced"},
		{"for this session only", on, segment.View{Name: "minimal", Session: true}, line1 + "\nsession: minimal"},
		{"only when changed, saved", auto, segment.View{Name: "reviewing"}, line1},
		{"only when changed, changed", auto, segment.View{Name: "reviewing", Unsaved: true}, line1 + "\nview: reviewing*"},
		{"a long name, cut keeping the start", on, segment.View{Name: "reviewing-the-renderer-and-fitting", Unsaved: true}, line1 + "\nview: reviewing-the-renderer-…*"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			v := variant{snap: s, git: repo(collect.Clean, 0, 0), choices: tt.choices, view: tt.view}
			if got := strings.Join(composed(t, v, 120, 1), "\n"); got != tt.want {
				t.Errorf("got\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// preset is the settings luma-hud resolves with a preset in effect, by
// name, as view.active in config.toml sets it: the preset as built, not a
// copy of its design written here.
func preset(t *testing.T, name string) variant {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "luma", "luma-hud", "config.toml")
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("[view]\nactive = \""+name+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := config.ResolveFor(func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return dir
		}
		return ""
	}, "")
	if r.View.Name != name || !r.View.Preset {
		t.Fatalf("view in effect %+v, want the preset %s", r.View, name)
	}
	return variant{resolved: &r.Settings}
}

// TestPresetMockups is each preset's mockup, as ADR-0020 asks, at 80
// columns with one line preferred.
func TestPresetMockups(t *testing.T) {
	t.Parallel()
	rest := presetSession(168_000, 42, 37, 40)
	tests := []struct {
		name string
		v    variant
		snap snapshot.Snapshot
		git  collect.Git
		want string
	}{
		{"balanced, at rest", preset(t, "balanced"), rest, repo(collect.Clean, 0, 0),
			"Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main"},
		{"balanced, with changes, behind and ahead", preset(t, "balanced"), rest, repo(collect.Dirty, 1, 2),
			"Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main* ⇣1⇡2"},
		{"minimal, at rest", preset(t, "minimal"), presetSession(120_000, 30, 37, 40), repo(collect.Clean, 0, 0),
			"Opus 4.5 (high) 30% | main"},
		{"minimal, compaction coming, off pace, changes made", preset(t, "minimal"), presetSession(290_000, 72, 52, 46), repo(collect.Dirty, 0, 0),
			"Opus 4.5 (high) 72% | 5h 52% | main*"},
		{"detailed, at rest", preset(t, "detailed"), rest, repo(collect.Clean, 0, 0),
			"Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20%\nluma-hud/ main"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			v := tt.v
			v.snap, v.git = tt.snap, tt.git
			if got := strings.Join(composed(t, v, 80, 1), "\n"); got != tt.want {
				t.Errorf("got\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}
