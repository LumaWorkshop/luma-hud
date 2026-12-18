package config_test

import (
	"errors"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/config"
)

// TestSetChangesOnlyItsLine checks set keeps comments and order, changing
// one line or adding one (S5).
func TestSetChangesOnlyItsLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text, key, value, want string
	}{
		{"a new file", "", "branch.cap", "30", "[branch]\ncap = 30\n"},
		{"replaces in place, keeping the comment",
			"# mine\n[branch]\ncap = 50  # wide\ndisabled = false\n", "branch.cap", "30",
			"# mine\n[branch]\ncap = 30  # wide\ndisabled = false\n"},
		{"replaces a quoted value",
			"[log]\nmax_size = \"100MB\" # big\n", "log.max_size", `"500MB"`,
			"[log]\nmax_size = \"500MB\" # big\n"},
		{"a dotted key at the top",
			"slim.default = \"slim.core\"\n", "slim.default", `"slim.minimal"`,
			"slim.default = \"slim.minimal\"\n"},
		{"adds under its table",
			"[branch]\ncap = 30\n\n[style]\nreach = \"value\"\n", "branch.disabled", "true",
			"[branch]\ncap = 30\ndisabled = true\n\n[style]\nreach = \"value\"\n"},
		{"adds a table at the end",
			"[branch]\ncap = 30\n", "style.reach", `"segment"`,
			"[branch]\ncap = 30\n\n[style]\nreach = \"segment\"\n"},
		{"a per-model override",
			"", "models.claude-sonnet.context.thresholds.warn_tokens", "40000",
			"[models.claude-sonnet]\ncontext.thresholds.warn_tokens = 40000\n"},
		{"a value with # inside quotes",
			"[layout.separator]\ndefault = \"#\"  # hash\n", "layout.separator.default", `"│"`,
			"[layout.separator]\ndefault = \"│\"  # hash\n"},
	}
	for _, tt := range tests {
		got, err := config.Set(tt.text, tt.key, tt.value)
		if err != nil || got != tt.want {
			t.Errorf("%s: got %q, %v\nwant %q", tt.name, got, err, tt.want)
		}
	}
}

// TestSetRefusesWhatOnlyAPersonCanChange checks a key in an inline table is
// left to a person, with the line to change (S5).
func TestSetRefusesWhatOnlyAPersonCanChange(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"branch = { cap = 30 }\n",
		"[branch]\nnote = \"\"\"\ncap = 1\n\"\"\"\ncap = 30\n",
	} {
		_, err := config.Set(text, "branch.cap", "40")
		var edit *config.EditError
		if !errors.As(err, &edit) || edit.Line == 0 {
			t.Errorf("%q: got %v", text, err)
		}
	}
}

func TestUnset(t *testing.T) {
	t.Parallel()
	got, was, err := config.Unset("# mine\n[branch]\ncap = 30\ndisabled = true\n", "branch.cap")
	if err != nil || !was || got != "# mine\n[branch]\ndisabled = true\n" {
		t.Errorf("got %q, %v, %v", got, was, err)
	}
	got, was, err = config.Unset("[branch]\ncap = 30\n\n[style]\nreach = \"segment\"\n", "branch.cap")
	if err != nil || !was || got != "[style]\nreach = \"segment\"\n" {
		t.Errorf("a table left empty should go: got %q, %v, %v", got, was, err)
	}
	got, was, err = config.Unset("[branch]\ncap = 30\n\n[style]\nreach = \"segment\"\n", "style.reach")
	if err != nil || !was || got != "[branch]\ncap = 30\n" {
		t.Errorf("the last table left empty should go: got %q, %v, %v", got, was, err)
	}
	got, was, err = config.Unset("[branch]\ncap = 30\n", "style.reach")
	if err != nil || was || got != "[branch]\ncap = 30\n" {
		t.Errorf("a key not set: got %q, %v, %v", got, was, err)
	}
}

func TestVerify(t *testing.T) {
	t.Parallel()
	if err := config.Verify("", "[branch]\ncap = 30\n", "branch.cap", "30"); err != nil {
		t.Error(err)
	}
	if err := config.Verify("", "[branch]\ncap = 3\n", "branch.cap", "3"); err == nil {
		t.Error("a value that fails its check should not verify")
	}
}
