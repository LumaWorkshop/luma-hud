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
		{"a new file", "", "git.branch.max_length", "30", "[git.branch]\nmax_length = 30\n"},
		{"replaces in place, keeping the comment",
			"# mine\n[git.branch]\nmax_length = 50  # wide\nshow = \"always\"\n", "git.branch.max_length", "30",
			"# mine\n[git.branch]\nmax_length = 30  # wide\nshow = \"always\"\n"},
		{"replaces a quoted value",
			"[log]\nmax_size = \"100MB\" # big\n", "log.max_size", `"500MB"`,
			"[log]\nmax_size = \"500MB\" # big\n"},
		{"a key at the top",
			"effort_expensive_from = \"xhigh\"\n", "effort_expensive_from", `"max"`,
			"effort_expensive_from = \"max\"\n"},
		{"adds under its table",
			"[git.branch]\nmax_length = 30\n\n[style]\nscheme = \"default\"\n", "git.branch.show", `"never"`,
			"[git.branch]\nmax_length = 30\nshow = \"never\"\n\n[style]\nscheme = \"default\"\n"},
		{"adds a table at the end",
			"[git.branch]\nmax_length = 30\n", "style.scheme", `"none"`,
			"[git.branch]\nmax_length = 30\n\n[style]\nscheme = \"none\"\n"},
		{"a key with no table, in a new file", "", "effort_expensive_from", `"high"`, "effort_expensive_from = \"high\"\n"},
		{"a key with no table goes before the first table",
			"# mine\n[git.branch]\nmax_length = 30\n", "effort_expensive_from", `"high"`,
			"# mine\neffort_expensive_from = \"high\"\n\n[git.branch]\nmax_length = 30\n"},
		{"a per-model override",
			"", "models.claude-sonnet.effort_expensive_from", `"max"`,
			"[models.claude-sonnet]\neffort_expensive_from = \"max\"\n"},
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
		"git.branch = { max_length = 30 }\n",
		"[git.branch]\nnote = \"\"\"\nmax_length = 1\n\"\"\"\nmax_length = 30\n",
	} {
		_, err := config.Set(text, "git.branch.max_length", "40")
		var edit *config.EditError
		if !errors.As(err, &edit) || edit.Line == 0 {
			t.Errorf("%q: got %v", text, err)
		}
	}
}

func TestUnset(t *testing.T) {
	t.Parallel()
	got, was, err := config.Unset("# mine\n[git.branch]\nmax_length = 30\nshow = \"never\"\n", "git.branch.max_length")
	if err != nil || !was || got != "# mine\n[git.branch]\nshow = \"never\"\n" {
		t.Errorf("got %q, %v, %v", got, was, err)
	}
	got, was, err = config.Unset("[git.branch]\nmax_length = 30\n\n[style]\nscheme = \"none\"\n", "git.branch.max_length")
	if err != nil || !was || got != "[style]\nscheme = \"none\"\n" {
		t.Errorf("a table left empty should go: got %q, %v, %v", got, was, err)
	}
	got, was, err = config.Unset("[git.branch]\nmax_length = 30\n\n[style]\nscheme = \"none\"\n", "style.scheme")
	if err != nil || !was || got != "[git.branch]\nmax_length = 30\n" {
		t.Errorf("the last table left empty should go: got %q, %v, %v", got, was, err)
	}
	got, was, err = config.Unset("[git.branch]\nmax_length = 30\n", "style.scheme")
	if err != nil || was || got != "[git.branch]\nmax_length = 30\n" {
		t.Errorf("a key not set: got %q, %v, %v", got, was, err)
	}
}

func TestVerify(t *testing.T) {
	t.Parallel()
	if err := config.Verify("", "[git.branch]\nmax_length = 30\n", "git.branch.max_length", "30"); err != nil {
		t.Error(err)
	}
	if err := config.Verify("", "[git.branch]\nmax_length = 3\n", "git.branch.max_length", "3"); err == nil {
		t.Error("a value that fails its check should not verify")
	}
}
