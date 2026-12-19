package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/config"
)

// TestEverySettingIsDescribed is R19's check: every setting is one of the
// kinds listed, and each has a description.
func TestEverySettingIsDescribed(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, s := range config.Table() {
		if s.Description == "" {
			t.Errorf("%s has no description", s.Key)
		}
		if s.Kind == 0 {
			t.Errorf("%s has no kind", s.Key)
		}
		if seen[s.Key] {
			t.Errorf("%s is listed twice", s.Key)
		}
		seen[s.Key] = true
		if got, err := s.Parse(s.Default); err != nil || got != s.Default {
			t.Errorf("%s: its default %q reads as %q, %v", s.Key, s.Default, got, err)
		}
	}
}

// TestParseWritesOneForm checks values are taken as people write them and
// kept in one form (S8), and that each check refuses what it should.
func TestParseWritesOneForm(t *testing.T) {
	t.Parallel()
	tests := []struct {
		key, in, want, err string
	}{
		{"git.branch.max_length", "30", "30", ""},
		{"git.branch.max_length", "3", "", "must be 8 or more"},
		{"git.branch.max_length", "thirty", "", "give a whole number, such as 50"},
		{"context.thresholds.warn_margin", "128_000", "128000", ""},
		{"context.gauge.cells", "11", "", "must be 10 or less"},
		{"log.max_size", "500mb", "500MB", ""},
		{"log.max_size", "1GB", "1GB", ""},
		{"log.max_size", "5MB", "", "must be 10MB or more"},
		{"debug.for", "4H", "4h", ""},
		{"debug.for", "2d", "2d", ""},
		{"debug.for", "30s", "", "must be 1m or more"},
		{"context.gauge.show", "sometimes", "", "allowed: never, always, auto"},
		{"usage.seven_day.show", "always", "always", ""},
		{"style.scheme", "none", "none", ""},
		{"layout.separator.default", "│", "│", ""},
		{"layout.separator.default", "-->-", "", "at most 3 columns"},
		{"layout.separator.default", "\x1b[31m", "", "give visible text"},
		{"git.disabled", "yes", "", "allowed: true, false"},
		{"usage.five_hour.color_when", "critical", "[critical]", ""},
	}
	for _, tt := range tests {
		s, _, err := config.Lookup(tt.key)
		if err != nil {
			t.Fatalf("%s: %v", tt.key, err)
		}
		got, err := s.Parse(tt.in)
		switch {
		case tt.err != "" && (err == nil || err.Error() != tt.err):
			t.Errorf("%s %q: error %v, want %q", tt.key, tt.in, err, tt.err)
		case tt.err == "" && (err != nil || got != tt.want):
			t.Errorf("%s %q: got %q, %v, want %q", tt.key, tt.in, got, err, tt.want)
		}
	}
}

func TestLookup(t *testing.T) {
	t.Parallel()
	if _, name, err := config.Lookup("models.claude-sonnet.effort_expensive_from"); err != nil || name != "claude-sonnet" {
		t.Errorf("a per-model override: %q, %v", name, err)
	}
	for _, key := range []string{"git.brnach.max_length", "models.claude-sonnet.git.branch.max_length", "models.gpt-5.1.effort_expensive_from", "models"} {
		if _, _, err := config.Lookup(key); err == nil {
			t.Errorf("%s should name no setting", key)
		}
	}
	if got := config.Nearest("git.brnach.max_length"); got != "git.branch.max_length" {
		t.Errorf("Nearest: %q", got)
	}
	if got := config.Nearest("nothing.like.it"); got != "" {
		t.Errorf("Nearest of nothing close: %q", got)
	}
}

// TestParseFile checks how each mistake in a file is reported, and that a
// bad value loses only itself (S7).
func TestParseFile(t *testing.T) {
	t.Parallel()
	got, problems := config.Parse(`# mine
layout.separator.default = "│"

[git]
disabled = true

[git.branch]
max_length = "30"

[gti.branch]
max_length = 30

[models.claude-sonnet]
effort_expensive_from = "max"
`)
	want := map[string]string{
		"layout.separator.default":                   "│",
		"git.disabled":                               "true",
		"models.claude-sonnet.effort_expensive_from": "max",
	}
	if len(got) != len(want) {
		t.Errorf("got %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	var lines []string
	for _, p := range problems {
		lines = append(lines, p.String())
	}
	wantProblems := "git.branch.max_length: write it without quotes, such as 50\nunknown key gti.branch.max_length; did you mean git.branch.max_length?"
	if strings.Join(lines, "\n") != wantProblems {
		t.Errorf("problems:\n%s\nwant\n%s", strings.Join(lines, "\n"), wantProblems)
	}

	_, problems = config.Parse("[git.branch]\nmax_length 30\n")
	if len(problems) != 1 || problems[0].Line != 2 || !strings.HasPrefix(problems[0].String(), "line 2: ") {
		t.Errorf("a syntax error should name its line: %v", problems)
	}
}

// TestResolve checks the layers: the defaults, then the file, each value
// with its source.
func TestResolve(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	getenv := func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return dir
		}
		return ""
	}
	r := config.Resolve(getenv)
	if len(r.Problems) != 0 || r.Settings.Separator != "|" || r.Values["git.branch.max_length"].From != config.FromDefault {
		t.Fatalf("no file should mean the defaults: %+v", r)
	}
	file := filepath.Join(dir, "luma", "luma-hud", "config.toml")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`[log]
max_size = "500MB"
[debug]
for = "4h"
[git]
disabled = true
[usage.seven_day]
show = "always"
color_when = []
[models.claude-opus-6]
effort_expensive_from = "max"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	r = config.Resolve(getenv)
	s := r.Settings
	switch {
	case len(r.Problems) != 0:
		t.Errorf("problems: %v", r.Problems)
	case s.LogMaxSize != 500<<20 || s.DebugFor != 4*time.Hour || !s.Choices.Disabled["git"]:
		t.Errorf("file values not applied: %+v", s)
	case s.Choices.Segments["usage.seven_day"].Show != "always" || len(s.Choices.Segments["usage.seven_day"].ColorWhen) != 0:
		t.Errorf("a segment's settings: %+v", s.Choices.Segments["usage.seven_day"])
	case r.Values["log.max_size"] != config.Value{Written: "500MB", From: config.FromFile}:
		t.Errorf("source: %+v", r.Values["log.max_size"])
	case s.Segments.ExpensiveFrom("claude-opus-6-0") != "max" || s.Segments.ExpensiveFrom("claude-opus-5-5") != "xhigh":
		t.Errorf("a per-model override should apply to its model alone")
	}

	if err := os.WriteFile(file, []byte("[git\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r = config.Resolve(getenv)
	if len(r.Problems) != 1 || r.Settings.Segments.GitBranchMaxLength != 50 {
		t.Errorf("a broken file should give the defaults and one problem: %+v", r.Problems)
	}
}

// TestExpensiveFromLongestPrefix checks which effort is expensive for a
// model: the longest prefix in the model table wins, then the default
// (S11).
func TestExpensiveFromLongestPrefix(t *testing.T) {
	t.Parallel()
	from := config.Defaults().Segments.ExpensiveFrom
	for model, want := range map[string]string{
		"claude-opus-5-5":   "xhigh",
		"claude-opus-6-0":   "xhigh",
		"claude-sonnet-4-5": "xhigh",
		"claude-haiku-4-5":  "max",
		"claude-nova-1-0":   "xhigh",
		"qwen3-coder-30b":   "xhigh",
		"":                  "xhigh",
	} {
		if got := from(model); got != want {
			t.Errorf("%s: %s, want %s", model, got, want)
		}
	}
}
