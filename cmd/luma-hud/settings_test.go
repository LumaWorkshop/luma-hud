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
		{[]string{"set", "branch.cap", "30"}, exitOK,
			"set  branch.cap = 30\n  ~/.config/luma/luma-hud/config.toml\n  was 50, the default\n"},
		{[]string{"set", "branch.cap", "30"}, exitOK,
			"set  branch.cap = 30\n  ~/.config/luma/luma-hud/config.toml\n  already 30\n"},
		{[]string{"set", "log.max_size", "500mb"}, exitOK,
			"set  log.max_size = 500MB\n  ~/.config/luma/luma-hud/config.toml\n  was 100MB, the default\n"},
		{[]string{"set", "branch.cap", "30", "40"}, exitCouldNt,
			"branch.cap takes one value\n  quote it if it has spaces: luma-hud set branch.cap \"30 40\"\n"},
		{[]string{"set", "brnach.cap", "30"}, exitCouldNt,
			"No setting is called brnach.cap\n\nDid you mean:\n  luma-hud set branch.cap 30\n\nSee every setting with:\n  luma-hud settings\n"},
		{[]string{"set", "style.reach", "all"}, exitCouldNt,
			"style.reach cannot be all\n  allowed: value, segment\n"},
		{[]string{"set", "models.claude-sonnet.context.thresholds.warn_tokens", "40000"}, exitOK,
			"set  models.claude-sonnet.context.thresholds.warn_tokens = 40000\n  ~/.config/luma/luma-hud/config.toml\n  was 32000, from the model table\n"},
		{[]string{"unset", "branch.cap"}, exitOK,
			"unset  branch.cap\n  ~/.config/luma/luma-hud/config.toml\n  now 50, the default\n"},
		{[]string{"unset", "branch.cap"}, exitOK,
			"unset  branch.cap\n  ~/.config/luma/luma-hud/config.toml\n  not set there; 50, the default\n"},
	}
	for _, tt := range tests {
		out, code := s.run(tt.args...)
		if code != tt.code || out != tt.want {
			t.Errorf("%v: exit %d\n%s\nwant exit %d\n%s", tt.args, code, out, tt.code, tt.want)
		}
	}
	want := "[log]\nmax_size = \"500MB\"\n\n[models.claude-sonnet]\ncontext.thresholds.warn_tokens = 40000\n"
	if got := s.read(s.configFile()); got != want {
		t.Errorf("config.toml:\n%s\nwant\n%s", got, want)
	}
}

// TestSetKeepsComments checks set changes one line of a file a person wrote,
// and nothing else (S5).
func TestSetKeepsComments(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.configFile(), "# my settings\n\n[branch]\ncap = 50 # wide\n")
	if out, code := s.run("set", "branch.cap", "30"); code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if got := s.read(s.configFile()); got != "# my settings\n\n[branch]\ncap = 30 # wide\n" {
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
		{"[branch\n", "~/.config/luma/luma-hud/config.toml has a mistake\n  line 2: "},
		{"branch = { cap = 50 }\n", "branch.cap cannot be changed safely in ~/.config/luma/luma-hud/config.toml\n  line 1: "},
	}
	for _, tt := range tests {
		s := newSandbox(t, true)
		s.write(s.configFile(), tt.file)
		out, code := s.run("set", "branch.cap", "30")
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
	s.write(s.configFile(), "slim.default = \"slim.minimal\"\n[branch]\ncap = 3\n[brnach]\ncap = 30\n")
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
		"slim.default  slim.minimal  config.toml\n",
		"branch.cap  50  default\n",
		"branch.disabled  false  default\n",
		"luma-hud: config.toml: branch.cap: must be 8 or more; using the default\n",
		"luma-hud: config.toml: unknown key brnach.cap; did you mean branch.cap?; ignored\n",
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
	if out, code := s.run("set", "slim.default", "slim.minimal"); code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if out, _ := s.runAt(fixedNow(), fixture(t, "past-best-over-pace"), "render"); out != "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 61%\n" {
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
	s.write(s.configFile(), "[branch]\ncap = 3\n[brnach]\ncap = 30\n")
	out, code := s.run("doctor")
	for _, want := range []string{
		"[problem]  settings             config.toml: branch.cap: must be 8 or more; using the default\n",
		"Fix it with: luma-hud unset branch.cap\n",
		"[warning]  settings             config.toml: unknown key brnach.cap; did you mean branch.cap?\n",
		"1 problem found, and 1 warning.\n",
	} {
		if code != exitRefused || !strings.Contains(out, want) {
			t.Errorf("exit %d, missing %q in:\n%s", code, want, out)
		}
	}
	s.write(s.configFile(), "[branch\n")
	if out, _ := s.run("doctor"); !strings.Contains(out, "[problem]  settings             config.toml line 2: ") {
		t.Errorf("a broken file: %s", out)
	}
}
