package config

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Prefs are a person's settings for one segment, with their defaults filled
// in from its design.
type Prefs struct {
	Show             segment.Choice
	ShowWhen         []string
	ColorWhen        []string
	ColorUnlessShown []string
}

// Choices are a person's settings about what shows and what is colored:
// each segment's, by name, and the facets turned off.
type Choices struct {
	Segments map[string]Prefs
	// Disabled holds the facets turned off, by name, such as "git". A facet
	// off hides its segments and leaves their own settings as they are.
	Disabled map[string]bool
	// StartsFromLine is each segment group's starts_from_line, by name, such
	// as "group.git_overview": the highest line it may use. Layout, which
	// can be moved, like a widget on a dashboard (P41).
	StartsFromLine map[string]int
	// StartsNewLine holds the segment groups that always begin a line of
	// their own, by name: starts_new_line, over its design's default.
	StartsNewLine map[string]bool
}

// segmentTable is the settings v0.4's segments read: the preferred line
// max, each facet off, and each segment's choice and color, made from its
// design so each default lives in one place
// (docs/design/research-settings.md, Decided since). A segment has a key
// only where its design reads one.
func segmentTable(groups []segment.Group) []Setting {
	rows := []Setting{
		{Key: "layout.preferred_line_max", Kind: KindNumber, Default: "1", Min: 1, Max: 10,
			Description: "The most lines you would like the composite to take; it guides and never hides anything"},
		{Key: "layout.line_max", Kind: KindNumber, Default: "0", Min: 0, Max: 10,
			Description: "A view's own line max, used in place of the preferred line max while it is in effect; 0 for none"},
	}
	rows = append(rows, valueRows()...)
	var facets []string
	for _, g := range groups {
		for _, s := range g.Segments {
			if f := s.Facet(); !slices.Contains(facets, f) {
				facets = append(facets, f)
			}
		}
	}
	for _, f := range facets {
		if !hasRequired(groups, f) {
			rows = append(rows, Setting{Key: f + ".disabled", Kind: KindSwitch, Default: "false",
				Description: "Hide every " + f + " segment, keeping each one's own settings"})
		}
	}
	for _, g := range groups {
		rows = append(rows, Setting{Key: g.Name + ".starts_from_line", Kind: KindNumber, Default: "1", Min: 1, Max: 10,
			Description: "The highest line " + g.Name + " may use: placed on it or lower, and backfilling only from it down"})
		rows = append(rows, Setting{Key: g.Name + ".starts_new_line", Kind: KindSwitch, Default: strconv.FormatBool(g.StartsNewLine),
			Description: "Whether " + g.Name + " always begins a line of its own, after the lines before it"})
	}
	for _, g := range groups {
		for _, s := range g.Segments {
			rows = append(rows, rowsFor(g, s)...)
		}
	}
	return rows
}

// valueRows are the settings about the segments' values, in line order, as
// each segment group's design lists them under Settings read.
func valueRows() []Setting {
	efforts := segment.Efforts()
	return []Setting{
		{Key: "effort_expensive_from", Kind: KindChoice, Default: "xhigh", Choices: efforts, PerModel: true,
			Description: "The effort from which model.effort is expensive, for a model the model table does not know"},
		{Key: "context.thresholds.warn_margin", Kind: KindNumber, Default: "100000", Min: 0,
			Description: "Context is warn with fewer tokens than this left before compaction"},
		{Key: "context.thresholds.critical_margin", Kind: KindNumber, Default: "40000", Min: 0,
			Description: "Context is critical with fewer tokens than this left before compaction"},
		{Key: "context.gauge.cells", Kind: KindNumber, Default: "8", Min: 5, Max: 10,
			Description: "How many cells the context gauge has, from 5 to 10"},
		{Key: "usage.five_hour.shown_before_reset", Kind: KindNumber, Default: "10", Min: 0, Max: 300,
			Description: "Minutes before a reset in which the five-hour window shows, set to auto with before_reset"},
		{Key: "usage.five_hour.shown_after_reset", Kind: KindNumber, Default: "10", Min: 0, Max: 300,
			Description: "Minutes after a reset in which the five-hour window shows, set to auto with after_reset"},
		{Key: "usage.five_hour.warn_before_reset", Kind: KindNumber, Default: "0", Min: 0, Max: 300,
			Description: "Minutes before a reset in which the five-hour window is warn; 0 for never"},
		{Key: "usage.five_hour.warn_after_reset", Kind: KindNumber, Default: "0", Min: 0, Max: 300,
			Description: "Minutes after a reset in which the five-hour window is warn; 0 for never"},
		{Key: "cost.session.warn_over", Kind: KindNumber, Default: "3", Min: 0,
			Description: "The session's cost is warn over this many dollars"},
		{Key: "cost.session.critical_over", Kind: KindNumber, Default: "8", Min: 0,
			Description: "The session's cost is critical over this many dollars"},
		{Key: "project.folder_name.max_length", Kind: KindNumber, Default: "24", Min: 8,
			Description: "The most columns the project's folder name takes, however wide the terminal"},
		{Key: "project.folder_name.trailing_slash", Kind: KindSwitch, Default: "false",
			Description: "A slash after the project's folder name, luma-hud/, so it reads as a folder"},
		{Key: "git.label.style", Kind: KindChoice, Default: segment.LabelNerd, Choices: []string{segment.LabelNerd, segment.LabelSymbol, segment.LabelText},
			Description: "The label before the branch: the Nerd Font branch glyph, the symbol ⎇, or git:"},
		{Key: "meta.view.max_length", Kind: KindNumber, Default: "24", Min: 8,
			Description: "The most columns the view's name takes, however wide the terminal"},
		{Key: "git.branch.max_length", Kind: KindNumber, Default: "50", Min: 8,
			Description: "The most columns the branch takes, however wide the terminal"},
		{Key: "git.commits_behind.threshold", Kind: KindNumber, Default: "0", Min: 0,
			Description: "Commits behind upstream colored when more than this many"},
		{Key: "git.commits_behind.color_as", Kind: KindChoice, Default: segment.ClassWarn, Choices: []string{segment.ClassWarn, segment.ClassRemoved},
			Description: "Commits behind colored as warn, by urgency, or removed, like a diff"},
		{Key: "git.commits_ahead.threshold", Kind: KindNumber, Default: "5", Min: 0,
			Description: "Commits ahead of upstream colored when more than this many"},
		{Key: "git.commits_ahead.color_as", Kind: KindChoice, Default: segment.ClassWarn, Choices: []string{segment.ClassWarn, segment.ClassAdded},
			Description: "Commits ahead colored as warn, by urgency, or added, like a diff"},
	}
}

// segmentSettings are the settings about the segments' values, from
// written values; num reads a number by key.
func segmentSettings(written map[string]string, get func(string) string, num func(string) int) segment.Settings {
	overrides := map[string]string{}
	for key, w := range written {
		if s, name, err := Lookup(key); err == nil && name != "" && s.Key == "effort_expensive_from" {
			overrides[name] = w
		}
	}
	unknown := get("effort_expensive_from")
	return segment.Settings{
		ExpensiveFrom: func(model string) string {
			for _, table := range []map[string]string{overrides, efforts()} {
				if v, ok := longestPrefix(model, table); ok {
					return v
				}
			}
			return unknown
		},
		WarnMargin:           num("context.thresholds.warn_margin"),
		CriticalMargin:       num("context.thresholds.critical_margin"),
		GaugeCells:           num("context.gauge.cells"),
		MetaViewMaxLength:    num("meta.view.max_length"),
		ShownBeforeReset:     minutes(num("usage.five_hour.shown_before_reset")),
		ShownAfterReset:      minutes(num("usage.five_hour.shown_after_reset")),
		WarnBeforeReset:      minutes(num("usage.five_hour.warn_before_reset")),
		WarnAfterReset:       minutes(num("usage.five_hour.warn_after_reset")),
		CostWarnOver:         float64(num("cost.session.warn_over")),
		CostCriticalOver:     float64(num("cost.session.critical_over")),
		GitLabelStyle:        get("git.label.style"),
		GitBranchMaxLength:   num("git.branch.max_length"),
		GitBehindThreshold:   num("git.commits_behind.threshold"),
		GitBehindColorAs:     get("git.commits_behind.color_as"),
		GitAheadThreshold:    num("git.commits_ahead.threshold"),
		GitAheadColorAs:      get("git.commits_ahead.color_as"),
		ProjectMaxLength:     num("project.folder_name.max_length"),
		ProjectTrailingSlash: get("project.folder_name.trailing_slash") == "true",
	}
}

// minutes is a whole number of minutes as a duration.
func minutes(n int) time.Duration {
	return time.Duration(n) * time.Minute
}

// longestPrefix finds a model in a table by its name, then each shorter name
// before a hyphen: claude-opus-6-0, claude-opus-6, claude-opus, claude.
func longestPrefix(model string, table map[string]string) (string, bool) {
	for name := model; name != ""; {
		if v, ok := table[name]; ok {
			return v, true
		}
		i := strings.LastIndex(name, "-")
		if i < 0 {
			break
		}
		name = name[:i]
	}
	return "", false
}

// rowsFor are one segment's choice and color settings.
func rowsFor(g segment.Group, s segment.Segment) []Setting {
	var rows []Setting
	if !s.Required {
		show := s.Show
		if show == "" {
			show = segment.Always
		}
		rows = append(rows, Setting{Key: s.Name + ".show", Kind: KindChoice, Default: string(show),
			Choices:     []string{string(segment.Never), string(segment.Always), string(segment.Auto)},
			Description: "When " + s.Name + " shows: never, always, or auto, while relevant"})
	}
	if len(s.Conditions) > 0 {
		var names, ticked []string
		for _, c := range s.Conditions {
			names = append(names, c.Name)
			if c.Ticked {
				ticked = append(ticked, c.Name)
			}
		}
		rows = append(rows, Setting{Key: s.Name + ".show_when", Kind: KindList, Default: list(ticked), Choices: names,
			Description: "The conditions that show " + s.Name + " when it is set to auto"})
	}
	if s.ColorWhen != nil {
		rows = append(rows, Setting{Key: s.Name + ".color_when", Kind: KindList, Default: list(s.ColorWhen),
			Choices:     []string{segment.ColorUnknown, segment.ColorWarn, segment.ColorCritical},
			Description: "When " + s.Name + " is colored: unknown; warn, which brings critical; or critical"})
	}
	if s.ColorUnlessShown != nil {
		var others []string
		for _, o := range g.Segments {
			if o.Name != s.Name {
				others = append(others, o.Name)
			}
		}
		rows = append(rows, Setting{Key: s.Name + ".color_unless_shown", Kind: KindList, Default: list(s.ColorUnlessShown), Choices: others,
			Description: "Segments that, while shown, keep " + s.Name + " plain"})
	}
	return rows
}

func hasRequired(groups []segment.Group, facet string) bool {
	for _, g := range groups {
		for _, s := range g.Segments {
			if s.Required && s.Facet() == facet {
				return true
			}
		}
	}
	return false
}

// list is words in a list's written form.
func list(words []string) string {
	return "[" + strings.Join(words, ", ") + "]"
}

// choices are the settings about what shows and what is colored, from
// written values.
func choices(groups []segment.Group, get func(string) string) Choices {
	c := Choices{Segments: map[string]Prefs{}, Disabled: map[string]bool{}, StartsFromLine: map[string]int{}, StartsNewLine: map[string]bool{}}
	for _, g := range groups {
		if n, err := strconv.Atoi(get(g.Name + ".starts_from_line")); err == nil && n > 1 {
			c.StartsFromLine[g.Name] = n
		}
		if get(g.Name+".starts_new_line") == "true" {
			c.StartsNewLine[g.Name] = true
		}
	}
	for _, row := range segmentTable(groups) {
		if f, ok := strings.CutSuffix(row.Key, ".disabled"); ok && get(row.Key) == "true" {
			c.Disabled[f] = true
		}
	}
	for _, g := range groups {
		for _, s := range g.Segments {
			p := Prefs{Show: segment.Always}
			if !s.Required {
				p.Show = segment.Choice(get(s.Name + ".show"))
			}
			if len(s.Conditions) > 0 {
				p.ShowWhen = nonNil(Words(get(s.Name + ".show_when")))
			}
			if s.ColorWhen != nil {
				p.ColorWhen = nonNil(Words(get(s.Name + ".color_when")))
			}
			if s.ColorUnlessShown != nil {
				p.ColorUnlessShown = nonNil(Words(get(s.Name + ".color_unless_shown")))
			}
			c.Segments[s.Name] = p
		}
	}
	return c
}

// nonNil keeps an empty list a setting of its own, not the default.
func nonNil(words []string) []string {
	if words == nil {
		return []string{}
	}
	return words
}
