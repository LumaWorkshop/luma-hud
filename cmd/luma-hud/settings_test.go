package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func (s sandbox) configFile() string {
	return filepath.Join(s.home, ".config", "luma", "luma-hud", "config.toml")
}

// TestSetAndUnset checks the messages and exit codes of S6, and that each
// change reaches the file and the line.
func TestSetAndUnset(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"set", "git.branch.max_length", "30"}, exitOK,
			"set  git.branch.max_length = 30\n  ~/.config/luma/luma-hud/config.toml\n  was 50, the default\n"},
		{[]string{"set", "git.branch.max_length", "30"}, exitOK,
			"set  git.branch.max_length = 30\n  ~/.config/luma/luma-hud/config.toml\n  already 30\n"},
		{[]string{"set", "log.max_size", "500mb"}, exitOK,
			"set  log.max_size = 500MB\n  ~/.config/luma/luma-hud/config.toml\n  was 100MB, the default\n"},
		{[]string{"set", "git.branch.max_length", "30", "40"}, exitCouldNt,
			"git.branch.max_length takes one value\n  quote it if it has spaces: luma-hud set git.branch.max_length \"30 40\"\n"},
		{[]string{"set", "git.brnach.max_length", "30"}, exitCouldNt,
			"No setting is called git.brnach.max_length\n\nDid you mean:\n  luma-hud set git.branch.max_length 30\n\nSee every setting with:\n  luma-hud settings\n"},
		{[]string{"set", "context.gauge.show", "sometimes"}, exitCouldNt,
			"context.gauge.show cannot be sometimes\n  allowed: never, always, auto\n"},
		{[]string{"set", "usage.five_hour.color_when", "amber"}, exitCouldNt,
			"usage.five_hour.color_when cannot be amber\n  allowed: unknown, warn, critical, or none\n"},
		{[]string{"set", "models.claude-sonnet.effort_expensive_from", "max"}, exitOK,
			"set  models.claude-sonnet.effort_expensive_from = max\n  ~/.config/luma/luma-hud/config.toml\n  was xhigh, from the model table\n"},
		{[]string{"unset", "git.branch.max_length"}, exitOK,
			"unset  git.branch.max_length\n  ~/.config/luma/luma-hud/config.toml\n  now 50, the default\n"},
		{[]string{"unset", "git.branch.max_length"}, exitOK,
			"unset  git.branch.max_length\n  ~/.config/luma/luma-hud/config.toml\n  not set there; 50, the default\n"},
	}
	for _, tt := range tests {
		out, code := s.run(tt.args...)
		if code != tt.code || out != tt.want {
			t.Errorf("%v: exit %d\n%s\nwant exit %d\n%s", tt.args, code, out, tt.code, tt.want)
		}
	}
	want := "[log]\nmax_size = \"500MB\"\n\n[models.claude-sonnet]\neffort_expensive_from = \"max\"\n"
	if got := s.read(s.configFile()); got != want {
		t.Errorf("config.toml:\n%s\nwant\n%s", got, want)
	}
}

// TestSetKeepsComments checks set changes one line of a file a person wrote,
// and nothing else (S5).
func TestSetKeepsComments(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.configFile(), "# my settings\n\n[git.branch]\nmax_length = 50 # wide\n")
	if out, code := s.run("set", "git.branch.max_length", "30"); code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if got := s.read(s.configFile()); got != "# my settings\n\n[git.branch]\nmax_length = 30 # wide\n" {
		t.Errorf("got %q", got)
	}
}

// TestSetRefuses checks set refuses, exit 1, a file it cannot change safely,
// and leaves it as it was.
func TestSetRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		file, want string
	}{
		{"[git\n", "~/.config/luma/luma-hud/config.toml has a mistake\n  line 2: "},
		{"git.branch = { max_length = 50 }\n", "git.branch.max_length cannot be changed safely in ~/.config/luma/luma-hud/config.toml\n  line 1: "},
	}
	for _, tt := range tests {
		s := newSandbox(t, true)
		s.write(s.configFile(), tt.file)
		out, code := s.run("set", "git.branch.max_length", "30")
		if code != exitRefused || !strings.HasPrefix(out, tt.want) {
			t.Errorf("%q: exit %d: %s", tt.file, code, out)
		}
		if got := s.read(s.configFile()); got != tt.file {
			t.Errorf("a refusal changed the file: %q", got)
		}
	}
}

// TestSettingsLists checks luma-hud settings shows every setting, with where
// each came from, and says what is wrong in the file (S9, S7).
func TestSettingsLists(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.configFile(), "layout.separator.default = \"│\"\n[git.branch]\nmax_length = 3\n[git.brnach]\nmax_length = 30\n")
	out, code := s.run("settings")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	// Columns are as wide as the longest key and value, so the test reads
	// them with every run of spaces as two.
	squeeze := regexp.MustCompile(` {2,}`)
	out = squeeze.ReplaceAllString(out, "  ")
	for _, want := range []string{
		"SETTING  VALUE  FROM\n",
		"layout.separator.default  │  config.toml\n",
		"git.branch.max_length  50  default\n",
		"git.disabled  false  default\n",
		"usage.seven_day.show_when  [off_pace, wont_make_it]  default\n",
		"luma-hud: config.toml: git.branch.max_length: must be 8 or more; using the default\n",
		"luma-hud: config.toml: unknown key git.brnach.max_length; did you mean git.branch.max_length?; ignored\n",
		"Your settings are in ~/.config/luma/luma-hud/config.toml\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

// TestSetReachesTheLine checks a setting changed with set is what the next
// render draws.
func TestSetReachesTheLine(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	if out, code := s.run("set", "model.effort.show", "never"); code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if out, _ := s.runAt(fixedNow(), fixture(t, "past-best-over-pace"), "render"); out != "Opus 4.5 ▓▓▓░░░░░ 42% 168K/400K | 5h 61%\n" {
		t.Errorf("got %q", out)
	}
}

// TestDoctorChecksSettings checks doctor reports each mistake in config.toml
// on its own row, with the command that fixes a bad value (S7).
func TestDoctorChecksSettings(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	if _, code := s.run("install"); code != exitOK {
		t.Fatal("install failed")
	}
	if out, _ := s.run("doctor"); !strings.Contains(out, "[ok]       settings             the defaults; no config.toml\n") {
		t.Errorf("no file: %s", out)
	}
	s.write(s.configFile(), "[git.branch]\nmax_length = 3\n[git.brnach]\nmax_length = 30\n")
	out, code := s.run("doctor")
	for _, want := range []string{
		"[problem]  settings             config.toml: git.branch.max_length: must be 8 or more; using the default\n",
		"Fix it with: luma-hud unset git.branch.max_length\n",
		"[warning]  settings             config.toml: unknown key git.brnach.max_length; did you mean git.branch.max_length?\n",
		"1 problem found, and 1 warning.\n",
	} {
		if code != exitRefused || !strings.Contains(out, want) {
			t.Errorf("exit %d, missing %q in:\n%s", code, want, out)
		}
	}
	s.write(s.configFile(), "[git\n")
	if out, _ := s.run("doctor"); !strings.Contains(out, "[problem]  settings             config.toml line 2: ") {
		t.Errorf("a broken file: %s", out)
	}
}
