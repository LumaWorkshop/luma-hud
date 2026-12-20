package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/collect"
)

// fixtureUpdate writes a last update from the standard harness fixture, as
// render would keep it, with Git as given, into a file of its own.
func (s sandbox) fixtureUpdate(file string, git *collect.Git) {
	s.t.Helper()
	in, err := os.ReadFile(filepath.Clean(filepath.Join("..", "..", "testdata", "claudecode", "standard.json")))
	if err != nil {
		s.t.Fatal(err)
	}
	// The session works in the sandbox's project, which is no repository.
	var m map[string]any
	if err := json.Unmarshal(in, &m); err != nil {
		s.t.Fatal(err)
	}
	m["cwd"] = s.project
	in, err = json.Marshal(m)
	if err != nil {
		s.t.Fatal(err)
	}
	data, err := json.Marshal(lastUpdate{Input: in, Columns: 80, Now: fixedNow(), Git: git})
	if err != nil {
		s.t.Fatal(err)
	}
	s.write(file, string(data))
}

// TestPrint checks print draws what render draws, from a session's last
// update or a saved one, and changes nothing (R45).
func TestPrint(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), nil)

	tests := []struct {
		args []string
		want string
	}{
		{[]string{"print"}, "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%\n\nsession fixture, 1 line at 80 columns\n"},
		{[]string{"print", "--session", "fixture"}, "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%\n\nsession fixture, 1 line at 80 columns\n"},
		{[]string{"print", "--with", "context.percent.show=always", "--with", "usage.five_hour.show=never"},
			"Opus 4.5 (high) ▓▓▓░░░░░ 42% 84K/200K\n\nsession fixture, 1 line at 80 columns\n"},
		{[]string{"print", "--without", "context.tokens.show"},
			"Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%\n\nsession fixture, 1 line at 80 columns\n"},
		{[]string{"print", "--columns", "40"}, "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K\n5h 37%\n\nsession fixture, 2 lines at 40 columns\n"},
		{[]string{"print", "--from", s.lastUpdateFile("fixture")}, "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%\n\nsession fixture, 1 line at 80 columns\n"},
	}
	for _, tt := range tests {
		out, code := s.run(tt.args...)
		if code != exitOK || out != tt.want {
			t.Errorf("%v: exit %d\n%s\nwant\n%s", tt.args, code, out, tt.want)
		}
	}
	if _, err := os.Stat(s.configFile()); err == nil {
		t.Error("print --with wrote config.toml")
	}
}

// TestPrintFrozen checks --frozen draws what render read, Git included,
// where print alone reads Git again.
func TestPrintFrozen(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), &collect.Git{Known: true, Branch: "fix-login"})
	if out, _ := s.run("print", "--frozen"); !strings.Contains(out, "| fix-login") {
		t.Errorf("--frozen: %s", out)
	}
	if out, _ := s.run("print"); strings.Contains(out, "fix-login") {
		t.Errorf("fresh, Git read again outside a repository: %s", out)
	}
}

// TestPrintRefusals checks what print says when it has nothing to draw.
func TestPrintRefusals(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"print"}, "No status line drawn yet\n  Luma HUD keeps each session's latest update once Claude Code runs it.\n  Check the setup with: luma-hud doctor\n"},
		{[]string{"print", "--session", "4f2a91c0-aaaa"}, "No update from session 4f2a91c0 yet\n  Luma HUD keeps one once it draws that session's status line.\n"},
		{[]string{"print", "--session", "../x"}, "\"../x\" is not a session id\n"},
	}
	for _, tt := range tests {
		out, code := s.run(tt.args...)
		if code != exitCouldNt || out != tt.want {
			t.Errorf("%v: exit %d\n%s\nwant\n%s", tt.args, code, out, tt.want)
		}
	}
	s.fixtureUpdate(s.lastUpdateFile("fixture"), nil)
	if out, code := s.run("print", "--with", "context.percent.show=sometimes"); code != exitCouldNt || !strings.Contains(out, "context.percent.show cannot be sometimes") {
		t.Errorf("a bad --with: exit %d\n%s", code, out)
	}
}

// TestPrintForceColor checks --force-color writes the color codes where
// print would otherwise leave them out, as in Claude Code's ! (spike S8).
func TestPrintForceColor(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), nil)
	if out, _ := s.run("print", "--given", "context.tokens=150K"); strings.Contains(out, "\x1b[") {
		t.Errorf("plain print wrote color codes: %q", out)
	}
	out, _ := s.run("print", "--given", "context.tokens=150K", "--force-color")
	if !strings.Contains(out, "\x1b[31m150K\x1b[0m") {
		t.Errorf("--force-color: %q", out)
	}
}
