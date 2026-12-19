package claudecode

import (
	"strings"
	"testing"
	"time"
)

func TestParseFull(t *testing.T) {
	t.Parallel()
	s, err := Parse(strings.NewReader(`{
		"session_id": "fixture",
		"model": {"id": "claude-opus-5-5", "display_name": "Opus"},
		"effort": {"level": "high"},
		"context_window": {"used_percentage": 42, "total_input_tokens": 84000, "context_window_size": 200000},
		"rate_limits": {"five_hour": {"used_percentage": 23.5, "resets_at": 1738425600}, "seven_day": {"used_percentage": 64, "resets_at": 1738900000}},
		"cost": {"total_cost_usd": 0.01234}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Model != "Opus 5.5" || s.ModelKey != "claude-opus-5-5" || s.Effort != "high" || s.SessionID != "fixture" {
		t.Errorf("model, effort or session: %+v", s)
	}
	if !s.Context.Known || s.Context.UsedPercent != 42 || s.Context.Tokens != 84000 || s.Context.WindowSize != 200000 {
		t.Errorf("context: %+v", s.Context)
	}
	if s.FiveHour == nil || s.FiveHour.UsedPercent != 23.5 || !s.FiveHour.ResetsAt.Equal(time.Unix(1738425600, 0)) {
		t.Errorf("five-hour: %+v", s.FiveHour)
	}
	if s.SevenDay == nil || s.SevenDay.UsedPercent != 64 || !s.SevenDay.ResetsAt.Equal(time.Unix(1738900000, 0)) {
		t.Errorf("seven-day: %+v", s.SevenDay)
	}
	if s.Cost == nil || s.Cost.USD != 0.01234 {
		t.Errorf("cost: %+v", s.Cost)
	}
}

func TestParseAbsentAndNull(t *testing.T) {
	t.Parallel()
	s, err := Parse(strings.NewReader(`{"model": {"display_name": "Opus"}, "context_window": {"used_percentage": null}}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Effort != "" || s.Context.Known || s.FiveHour != nil || s.SevenDay != nil || s.Cost != nil {
		t.Errorf("absent fields should stay unknown: %+v", s)
	}
}

func TestParseRefusesEmptyAndGarbage(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "  \n", "not json"} {
		if _, err := Parse(strings.NewReader(in)); err == nil {
			t.Errorf("Parse(%q) gave no error", in)
		}
	}
}

func TestModelName(t *testing.T) {
	t.Parallel()
	tests := []struct{ display, id, want string }{
		{"Opus", "claude-opus-5-5", "Opus 5.5"},
		{"Sonnet", "claude-sonnet-4-5-20250929", "Sonnet 4.5"},
		{"Claude Opus 4.1", "claude-opus-4-1", "Opus 4.1"},
		{"Opus", "", "Opus"},
		{"Haiku", "claude-3-5-haiku-20241022", "Haiku"},
		{"", "claude-opus-5-5", ""},
		{"Sonnet", "us.anthropic.claude-sonnet-4-5-20250929-v1:0", "Sonnet 4.5"},
		{"Opus", "claude-opus-5-5[1m]", "Opus 5.5"},
	}
	for _, tt := range tests {
		if got := modelName(tt.display, tt.id); got != tt.want {
			t.Errorf("modelName(%q, %q) = %q, want %q", tt.display, tt.id, got, tt.want)
		}
	}
}

// TestModelKey checks that a model reached through a cloud, a gateway or a
// pinned date is named the same as when it is reached directly.
func TestModelKey(t *testing.T) {
	t.Parallel()
	tests := []struct{ id, want string }{
		{"claude-opus-5-5", "claude-opus-5-5"},
		{"claude-sonnet-4-5-20250929", "claude-sonnet-4-5"},
		{"us.anthropic.claude-sonnet-4-5-20250929-v1:0", "claude-sonnet-4-5"},
		{"anthropic.claude-haiku-4-5-20251001-v1:0", "claude-haiku-4-5"},
		{"global.anthropic.claude-opus-5-5-v1:0", "claude-opus-5-5"},
		{"claude-sonnet-4-5@20250929", "claude-sonnet-4-5"},
		{"openrouter/anthropic/claude-sonnet-4.5", "claude-sonnet-4-5"},
		{"claude-opus-5-5[1m]", "claude-opus-5-5"},
		{"Claude-Opus-5-5", "claude-opus-5-5"},
		{"gpt-5.1-codex", "gpt-5-1-codex"},
		{"gemini-2.5-pro", "gemini-2-5-pro"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := modelKey(tt.id); got != tt.want {
			t.Errorf("modelKey(%q) = %q, want %q", tt.id, got, tt.want)
		}
	}
}

// TestParseKeepsWhatItCanRead checks a field of the wrong type drops only
// what it feeds, so the rest still draws (R9).
func TestParseKeepsWhatItCanRead(t *testing.T) {
	t.Parallel()
	s, err := Parse(strings.NewReader(`{
		"model": {"id": "claude-opus-4-5", "display_name": "Opus"},
		"effort": "high",
		"context_window": {"used_percentage": "42"},
		"rate_limits": {"five_hour": {"used_percentage": 37, "resets_at": 1738425600}, "seven_day": {"used_percentage": "41"}},
		"cost": {"total_cost_usd": "1.84"}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Model != "Opus 4.5" || s.Effort != "" || s.Context.Known || s.Cost != nil || s.SevenDay != nil {
		t.Errorf("each bad field should drop only itself: %+v", s)
	}
	if s.FiveHour == nil || s.FiveHour.UsedPercent != 37 {
		t.Errorf("the good window should stay: %+v", s.FiveHour)
	}
}

// TestParseUnknownIsNotZero checks null means unknown, never zero (R6).
func TestParseUnknownIsNotZero(t *testing.T) {
	t.Parallel()
	s, err := Parse(strings.NewReader(`{"rate_limits": {"five_hour": {"used_percentage": null}}, "context_window": {"used_percentage": 42, "total_input_tokens": -5}}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.FiveHour != nil {
		t.Errorf("a null share should leave the window unknown: %+v", s.FiveHour)
	}
	if !s.UsageWindows {
		t.Error("a reported window, even unknown, still marks a subscription")
	}
	if s.Context.Tokens != 0 {
		t.Errorf("negative tokens: %d", s.Context.Tokens)
	}
}

func TestParseOddText(t *testing.T) {
	t.Parallel()
	s, err := Parse(strings.NewReader("\xef\xbb\xbf" + `{"model": {"display_name": "Opus\n4.5"}}`))
	if err != nil {
		t.Fatalf("a byte order mark: %v", err)
	}
	if s.Model != "Opus 4.5" {
		t.Errorf("a newline in the name should read as a space: %q", s.Model)
	}
}

func TestParseProjectDir(t *testing.T) {
	t.Parallel()
	s, err := Parse(strings.NewReader(`{"workspace": {"current_dir": "/work/luma-hud/docs", "project_dir": "/work/luma-hud"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.ProjectDir != "/work/luma-hud" || s.Dir != "/work/luma-hud/docs" {
		t.Errorf("%+v", s)
	}
}
