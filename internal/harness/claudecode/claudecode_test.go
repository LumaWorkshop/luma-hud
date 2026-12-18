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
		"rate_limits": {"five_hour": {"used_percentage": 23.5, "resets_at": 1738425600}},
		"cost": {"total_cost_usd": 0.01234}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if s.Model != "Opus 5.5" || s.ModelFamily != "opus" || s.Effort != "high" || s.SessionID != "fixture" {
		t.Errorf("model, effort or session: %+v", s)
	}
	if !s.Context.Known || s.Context.UsedPercent != 42 || s.Context.Tokens != 84000 || s.Context.WindowSize != 200000 {
		t.Errorf("context: %+v", s.Context)
	}
	if s.FiveHour == nil || s.FiveHour.UsedPercent != 23.5 || !s.FiveHour.ResetsAt.Equal(time.Unix(1738425600, 0)) {
		t.Errorf("five-hour: %+v", s.FiveHour)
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
	if s.Effort != "" || s.Context.Known || s.FiveHour != nil || s.Cost != nil {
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
	}
	for _, tt := range tests {
		if got := modelName(tt.display, tt.id); got != tt.want {
			t.Errorf("modelName(%q, %q) = %q, want %q", tt.display, tt.id, got, tt.want)
		}
	}
}
