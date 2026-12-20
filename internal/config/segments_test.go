package config

import (
	"slices"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// toyGroups are two segment groups shaped as model's and context's: a
// required name, an effort with one condition and no color, and two context
// segments, one plain while the other is shown.
func toyGroups() []segment.Group {
	return []segment.Group{
		{Name: "group.model", Segments: []segment.Segment{
			{Name: "model.name", Required: true, ColorWhen: []string{}},
			{Name: "model.effort", Show: segment.Always, Conditions: []segment.Condition{
				{Name: "expensive", Tag: segment.TagSituational, Ticked: true},
			}},
		}},
		{Name: "group.context_overview", Segments: []segment.Segment{
			{Name: "context.percent", Show: segment.Always, ColorWhen: []string{"warn"}, ColorUnlessShown: []string{}, Conditions: []segment.Condition{
				{Name: "compaction_coming", Tag: segment.TagWarn, Ticked: true},
				{Name: "compaction_close", Tag: segment.TagCritical, Ticked: true},
			}},
			{Name: "context.tokens", Show: segment.Always, ColorWhen: []string{"warn"}, ColorUnlessShown: []string{"context.percent"}},
		}},
	}
}

// TestSegmentRows checks each segment has a key only where its design reads
// one, with its design's default.
func TestSegmentRows(t *testing.T) {
	t.Parallel()
	got := map[string]string{}
	var keys []string
	values := map[string]bool{}
	for _, s := range valueRows() {
		values[s.Key] = true
	}
	for _, s := range segmentTable(toyGroups()) {
		if values[s.Key] {
			continue
		}
		got[s.Key] = s.Default
		keys = append(keys, s.Key)
		if s.Description == "" {
			t.Errorf("%s has no description", s.Key)
		}
	}
	want := []string{
		"layout.preferred_line_max=1",
		"layout.line_max=0",
		"context.disabled=false",
		"group.model.starts_from_line=1",
		"group.model.starts_new_line=false",
		"group.context_overview.starts_from_line=1",
		"group.context_overview.starts_new_line=false",
		"model.name.color_when=[]",
		"model.effort.show=always",
		"model.effort.show_when=[expensive]",
		"context.percent.show=always",
		"context.percent.show_when=[compaction_coming, compaction_close]",
		"context.percent.color_when=[warn]",
		"context.percent.color_unless_shown=[]",
		"context.tokens.show=always",
		"context.tokens.color_when=[warn]",
		"context.tokens.color_unless_shown=[context.percent]",
	}
	var have []string
	for _, k := range keys {
		have = append(have, k+"="+got[k])
	}
	if strings.Join(have, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(have, "\n"), strings.Join(want, "\n"))
	}
}

func TestListParse(t *testing.T) {
	t.Parallel()
	s := Setting{Key: "usage.five_hour.color_when", Kind: KindList, Default: "[warn]",
		Choices: []string{"unknown", "warn", "critical"}}
	tests := []struct {
		in, want, err string
	}{
		{"warn", "[warn]", ""},
		{"warn critical", "[warn, critical]", ""},
		{"warn,critical", "[warn, critical]", ""},
		{"[warn, critical]", "[warn, critical]", ""},
		{"none", "[]", ""},
		{"null", "[]", ""},
		{"[]", "[]", ""},
		{"amber", "", "allowed: unknown, warn, critical, or none"},
	}
	for _, tt := range tests {
		got, err := s.Parse(tt.in)
		switch {
		case tt.err != "" && (err == nil || err.Error() != tt.err):
			t.Errorf("%q: error %v, want %q", tt.in, err, tt.err)
		case tt.err == "" && (err != nil || got != tt.want):
			t.Errorf("%q: got %q, %v; want %q", tt.in, got, err, tt.want)
		}
	}
	if got := s.TOML("[warn, critical]"); got != `["warn", "critical"]` {
		t.Errorf("TOML: got %s", got)
	}
	if got := s.TOML("[]"); got != "[]" {
		t.Errorf("TOML of none: got %s", got)
	}
}

// TestListsInTheFile checks lists read from config.toml, set and read back
// into choices, and a list where a word belongs refused.
func TestListsInTheFile(t *testing.T) {
	t.Parallel()
	rows := segmentTable(toyGroups())
	find := func(key string) Setting {
		i := slices.IndexFunc(rows, func(s Setting) bool { return s.Key == key })
		if i < 0 {
			t.Fatalf("no row %s", key)
		}
		return rows[i]
	}
	colorWhen := find("context.percent.color_when")
	for _, tt := range []struct {
		v    any
		want string
	}{
		{[]any{"critical"}, "[critical]"},
		{[]any{}, "[]"},
	} {
		if got, err := colorWhen.FromFile(tt.v); err != nil || got != tt.want {
			t.Errorf("%v: got %q, %v", tt.v, got, err)
		}
	}
	if _, err := colorWhen.FromFile("warn"); err == nil || !strings.Contains(err.Error(), `as a list, such as ["warn"]`) {
		t.Errorf("a word for a list: %v", err)
	}
	if _, err := find("context.disabled").FromFile([]any{"true"}); err == nil {
		t.Error("a list for a switch was taken")
	}

	written := map[string]string{
		"context.disabled":           "true",
		"model.effort.show":          "auto",
		"context.percent.color_when": "[]",
		"context.percent.show_when":  "[compaction_close]",
	}
	get := func(key string) string {
		if w, ok := written[key]; ok {
			return w
		}
		return find(key).Default
	}
	c := choices(toyGroups(), get)
	if !c.Disabled["context"] || c.Disabled["model"] {
		t.Errorf("disabled: %v", c.Disabled)
	}
	if p := c.Segments["model.effort"]; p.Show != segment.Auto || !slices.Equal(p.ShowWhen, []string{"expensive"}) {
		t.Errorf("model.effort: %+v", p)
	}
	if p := c.Segments["context.percent"]; p.ColorWhen == nil || len(p.ColorWhen) != 0 || !slices.Equal(p.ShowWhen, []string{"compaction_close"}) {
		t.Errorf("context.percent: %+v", p)
	}
	if p := c.Segments["context.tokens"]; !slices.Equal(p.ColorUnlessShown, []string{"context.percent"}) {
		t.Errorf("context.tokens: %+v", p)
	}
	if p := c.Segments["model.name"]; p.Show != segment.Always {
		t.Errorf("model.name: %+v", p)
	}
}

// TestSetKeepsAListsComment checks a list value is replaced whole, keeping
// what follows it on its line.
func TestSetKeepsAListsComment(t *testing.T) {
	t.Parallel()
	got, err := Set("[usage.five_hour]\ncolor_when = [\"warn\"] # amber, then red\n", "usage.five_hour.color_when", `["critical"]`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "[usage.five_hour]\ncolor_when = [\"critical\"] # amber, then red\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSetRefusesAListOverLines(t *testing.T) {
	t.Parallel()
	_, err := Set("[usage.five_hour]\ncolor_when = [\n  \"warn\",\n]\n", "usage.five_hour.color_when", `["critical"]`)
	if err == nil || !strings.Contains(err.Error(), "only a person can change safely") {
		t.Errorf("got %v", err)
	}
}
