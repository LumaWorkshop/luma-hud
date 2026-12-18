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
		{"branch.cap", "30", "30", ""},
		{"branch.cap", "3", "", "must be 8 or more"},
		{"branch.cap", "thirty", "", "give a whole number, such as 50"},
		{"context.thresholds.warn_tokens", "128_000", "128000", ""},
		{"context.thresholds.wrap_up_share", "15%", "15%", ""},
		{"context.thresholds.wrap_up_share", "0.15", "", "give a percentage, such as 10%"},
		{"context.thresholds.wrap_up_share", "60%", "", "must be 50% or less"},
		{"log.max_size", "500mb", "500MB", ""},
		{"log.max_size", "1GB", "1GB", ""},
		{"log.max_size", "5MB", "", "must be 10MB or more"},
		{"debug.for", "4H", "4h", ""},
		{"debug.for", "2d", "2d", ""},
		{"debug.for", "30s", "", "must be 1m or more"},
		{"style.reach", "all", "", "allowed: value, segment"},
		{"style.scheme", "none", "none", ""},
		{"layout.separator.default", "│", "│", ""},
		{"layout.separator.default", "-->-", "", "at most 3 columns"},
		{"layout.separator.default", "\x1b[31m", "", "give visible text"},
		{"branch.disabled", "yes", "", "allowed: true, false"},
		{"slim.default", "slim.minimal", "slim.minimal", ""},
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
	if _, name, err := config.Lookup("models.claude-sonnet.context.thresholds.warn_tokens"); err != nil || name != "claude-sonnet" {
		t.Errorf("a per-model override: %q, %v", name, err)
	}
	for _, key := range []string{"brnach.cap", "models.claude-sonnet.branch.cap", "models.gpt-5.1.context.thresholds.warn_tokens", "models"} {
		if _, _, err := config.Lookup(key); err == nil {
			t.Errorf("%s should name no setting", key)
		}
	}
	if got := config.Nearest("brnach.cap"); got != "branch.cap" {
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
slim.default = "slim.minimal"

[branch]
cap = "30"
disabled = true

[brnach]
cap = 30

[models.claude-sonnet]
context.thresholds.warn_tokens = 40000
`)
	want := map[string]string{
		"slim.default":    "slim.minimal",
		"branch.disabled": "true",
		"models.claude-sonnet.context.thresholds.warn_tokens": "40000",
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
	wantProblems := "branch.cap: write it without quotes, such as 50\nunknown key brnach.cap; did you mean branch.cap?"
	if strings.Join(lines, "\n") != wantProblems {
		t.Errorf("problems:\n%s\nwant\n%s", strings.Join(lines, "\n"), wantProblems)
	}

	_, problems = config.Parse("[branch]\ncap 30\n")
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
	if len(r.Problems) != 0 || r.Settings.View != "slim.core" || r.Values["branch.cap"].From != config.FromDefault {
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
[five_hour]
disabled = true
[models.claude-opus-6]
context.thresholds.warn_tokens = 200000
`), 0o600); err != nil {
		t.Fatal(err)
	}
	r = config.Resolve(getenv)
	s := r.Settings
	switch {
	case len(r.Problems) != 0:
		t.Errorf("problems: %v", r.Problems)
	case s.LogMaxSize != 500<<20 || s.DebugFor != 4*time.Hour || !s.Disabled["five_hour"]:
		t.Errorf("file values not applied: %+v", s)
	case r.Values["log.max_size"] != config.Value{Written: "500MB", From: config.FromFile}:
		t.Errorf("source: %+v", r.Values["log.max_size"])
	case s.Context.WarnAt("claude-opus-6-0") != 200_000 || s.Context.WarnAt("claude-opus-5-5") != 128_000:
		t.Errorf("a per-model override should apply to its model alone")
	}

	if err := os.WriteFile(file, []byte("[branch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r = config.Resolve(getenv)
	if len(r.Problems) != 1 || r.Settings.BranchCap != 50 {
		t.Errorf("a broken file should give the defaults and one problem: %+v", r.Problems)
	}
}

// TestWarnAtLongestPrefix checks which number applies to a model: the
// longest prefix wins, a person's override before the model table, then the
// default (S11).
func TestWarnAtLongestPrefix(t *testing.T) {
	t.Parallel()
	c := config.Defaults().Context
	c.Overrides = map[string]int{"claude-sonnet-4": 50_000, "gpt-5": 100_000}
	tests := []struct {
		model string
		want  int
	}{
		{"claude-opus-5-5", 128_000},
		{"claude-opus-6-0", 128_000},
		{"claude-sonnet-5-5", 32_000},
		{"claude-sonnet-4-5", 50_000},
		{"claude-haiku-4-5", 128_000},
		{"claude-nova-1-0", 128_000},
		{"gpt-5-1-codex", 100_000},
		{"qwen3-coder-30b", 128_000},
		{"", 128_000},
	}
	for _, tt := range tests {
		if got := c.WarnAt(tt.model); got != tt.want {
			t.Errorf("%s: %d, want %d", tt.model, got, tt.want)
		}
	}
}
