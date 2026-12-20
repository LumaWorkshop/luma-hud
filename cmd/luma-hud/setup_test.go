package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sandbox is a home folder, a project and a PATH of their own.
type sandbox struct {
	t       *testing.T
	home    string
	project string
	path    string
}

func newSandbox(t *testing.T, onPath bool) sandbox {
	t.Helper()
	root := t.TempDir()
	s := sandbox{t: t, home: filepath.Join(root, "home"), project: filepath.Join(root, "project")}
	// Go puts luma-hud under home by default.
	s.path = filepath.Join(s.home, "bin")
	for _, d := range []string{s.home, s.project, s.path} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if onPath {
		if err := os.WriteFile(filepath.Join(s.path, "luma-hud"), []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // an executable stand-in
			t.Fatal(err)
		}
	}
	return s
}

func (s sandbox) run(args ...string) (string, int) {
	s.t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, env{
		stdin:  strings.NewReader(""),
		stdout: &out,
		stderr: &errOut,
		getenv: func(k string) string {
			switch k {
			case "HOME":
				return s.home
			case "XDG_STATE_HOME":
				return filepath.Join(s.home, "state")
			case "PATH":
				return s.path
			}
			return ""
		},
		now:        fixedNow,
		getwd:      func() (string, error) { return s.project, nil },
		executable: func() (string, error) { return filepath.Join(s.path, "luma-hud"), nil },
	})
	return out.String() + errOut.String(), code
}

func (s sandbox) userSettings() string {
	return filepath.Join(s.home, ".claude", "settings.json")
}

func (s sandbox) write(path, content string) {
	s.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

func (s sandbox) read(path string) string {
	s.t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		s.t.Fatal(err)
	}
	return string(data)
}

func TestInstallWritesTheUserSettings(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	out, code := s.run("install")
	if code != exitOK || !strings.Contains(out, "Luma HUD is Claude Code's status line") {
		t.Fatalf("exit %d: %s", code, out)
	}
	// Relative to home: no username is written.
	want := "{\n  \"statusLine\": {\n    \"type\": \"command\",\n    \"command\": \"$HOME/bin/luma-hud render 2>/dev/null || echo 'luma-hud not installed: github.com/LumaWorkshop/luma-hud'\"\n  },\n" +
		"  \"permissions\": {\n    \"allow\": [\n      \"Bash(luma-hud *)\"\n    ]\n  }\n}\n"
	if got := s.read(s.userSettings()); got != want {
		t.Errorf("got\n%s", got)
	}
	if strings.Contains(s.read(s.userSettings()), s.home) {
		t.Error("the settings name the home folder")
	}
	if !strings.Contains(out, `If a dotfiles manager owns this file, add the entry there instead:`) {
		t.Errorf("no entry to paste: %s", out)
	}
	// A second run changes nothing and says so.
	out, code = s.run("install")
	if code != exitOK || !strings.Contains(out, "Luma HUD is Claude Code's status line\n  in ~/.claude/settings.json\n  runs $HOME/bin/luma-hud render 2>/dev/null || echo 'luma-hud not installed: github.com/LumaWorkshop/luma-hud'\n") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestInstallRefusesAnotherStatusLine(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	before := "{\n  \"theme\": \"dark\",\n  \"statusLine\": {\"type\": \"command\", \"command\": \"other.sh\"}\n}\n"
	s.write(s.userSettings(), before)
	out, code := s.run("install")
	if code != exitRefused || !strings.Contains(out, "luma-hud install --replace") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if got := s.read(s.userSettings()); got != before {
		t.Errorf("a refusal changed the file:\n%s", got)
	}
}

func TestReplaceThenUninstallRestores(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.userSettings(), `{"theme": "dark", "statusLine": {"type": "command", "command": "other.sh"}, "model": "opus"}`)
	if out, code := s.run("install", "--replace"); code != exitOK || !strings.Contains(out, "replaced other.sh") {
		t.Fatalf("exit %d: %s", code, out)
	}
	record := filepath.Join(s.home, "state", "luma", "luma-hud", "state.json")
	if got := s.read(record); !strings.Contains(got, `"replaced_status_lines"`) || !strings.Contains(got, "other.sh") {
		t.Errorf("state.json does not keep the replaced line:\n%s", got)
	}
	got := s.read(s.userSettings())
	if !strings.Contains(got, "luma-hud render") || strings.Index(got, "theme") > strings.Index(got, "model") {
		t.Errorf("other settings or their order changed:\n%s", got)
	}
	if out, code := s.run("uninstall"); code != exitOK || !strings.Contains(out, "restored other.sh") {
		t.Fatalf("exit %d: %s", code, out)
	}
	if got := s.read(s.userSettings()); !strings.Contains(got, "other.sh") || strings.Contains(got, "luma-hud") {
		t.Errorf("not restored:\n%s", got)
	}
	if _, err := os.Stat(record); !os.IsNotExist(err) {
		t.Errorf("state.json should be gone once there is nothing to remember: %v", err)
	}
}

// TestInstallThenUninstallRemoves checks the usual case: no status line was
// replaced, so uninstall removes the entry and leaves everything else.
func TestInstallThenUninstallRemoves(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.userSettings(), `{"theme": "dark", "model": "opus"}`)
	if out, code := s.run("install"); code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	out, code := s.run("uninstall")
	if code != exitOK || out != "Luma HUD is no longer Claude Code's status line\n  in ~/.claude/settings.json\n  removed the hud skill from ~/.claude/skills/hud\n" {
		t.Fatalf("exit %d: %s", code, out)
	}
	want := "{\n  \"theme\": \"dark\",\n  \"model\": \"opus\"\n}\n"
	if got := s.read(s.userSettings()); got != want {
		t.Errorf("got\n%s", got)
	}
	// A second run changes nothing and says so.
	out, code = s.run("uninstall")
	if code != exitOK || out != "Luma HUD is not Claude Code's status line\n  in ~/.claude/settings.json\n" {
		t.Errorf("exit %d: %s", code, out)
	}
}

// TestInstallJSONIsFoldedIn checks that v0.1.4's install.json is read, moved
// into state.json and removed, so uninstall still restores what it kept.
func TestInstallJSONIsFoldedIn(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	stateDir := filepath.Join(s.home, "state", "luma", "luma-hud")
	s.write(s.userSettings(), `{"statusLine": {"type": "command", "command": "$HOME/bin/luma-hud render"}}`)
	s.write(filepath.Join(stateDir, "install.json"), `{"replaced_status_lines": {"`+s.userSettings()+`": {"type": "command", "command": "other.sh"}}}`)
	if out, code := s.run("debug", "on"); code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(stateDir, "install.json")); !os.IsNotExist(err) {
		t.Errorf("install.json should be folded into state.json and removed: %v", err)
	}
	if got := s.read(filepath.Join(stateDir, "state.json")); !strings.Contains(got, "other.sh") || !strings.Contains(got, `"until"`) {
		t.Errorf("state.json should hold install's and debug's state:\n%s", got)
	}
	if out, code := s.run("uninstall"); code != exitOK || !strings.Contains(out, "restored other.sh") {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestUninstallLeavesAnotherStatusLine(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.userSettings(), `{"statusLine": {"type": "command", "command": "other.sh"}}`)
	out, code := s.run("uninstall")
	if code != exitOK || !strings.Contains(out, "other.sh is set there, and is left as it is") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestInstallProjectScope(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	out, code := s.run("install", "--project")
	if code != exitOK || !strings.Contains(out, "teammates without Luma HUD see where to get it") {
		t.Fatalf("exit %d: %s", code, out)
	}
	// Shared: the bare name, found on each person's PATH.
	if got := s.read(filepath.Join(s.project, ".claude", "settings.json")); !strings.Contains(got, `"command": "luma-hud render 2>/dev/null || echo`) {
		t.Errorf("got %s", got)
	}
}

func TestDoctor(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, false)
	out, code := s.run("doctor")
	if code != exitRefused || !strings.Contains(out, "[problem]  status line          not set up\n") || !strings.Contains(out, "Fix it with: luma-hud install\n") || !strings.HasSuffix(out, "1 problem found, and 0 warnings.\n") {
		t.Errorf("exit %d: %s", code, out)
	}

	s = newSandbox(t, true)
	if _, code := s.run("install"); code != exitOK {
		t.Fatal("install failed")
	}
	out, code = s.run("doctor")
	if code != exitOK || !strings.HasPrefix(out, "RESULT     CHECK                FOUND\n") || !strings.HasSuffix(out, "All checks passed.\n") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestDoctorExplainsTheLastFailure(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	if out, _ := s.run("render"); !strings.Contains(out, "run: luma-hud doctor") {
		t.Fatalf("render did not fall back: %s", out)
	}
	out, _ := s.run("doctor")
	if !strings.Contains(out, "[warning]  last render") || !strings.Contains(out, "the harness snapshot is empty") {
		t.Errorf("got %s", out)
	}
}

func TestDoctorFindsAMovedBinary(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.userSettings(), `{"statusLine": {"type": "command", "command": "~/gone/luma-hud render"}}`)
	out, code := s.run("doctor")
	if code != exitRefused || !strings.Contains(out, "~/gone/luma-hud is not there") {
		t.Fatalf("exit %d: %s", code, out)
	}
	// Installing again points it at this luma-hud.
	out, code = s.run("install")
	if code != exitOK || !strings.Contains(out, "updated from ~/gone/luma-hud render") {
		t.Errorf("exit %d: %s", code, out)
	}
	if out, code := s.run("doctor"); code != exitOK {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestDoctorChecksPathForABareName(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, false)
	s.write(s.userSettings(), `{"statusLine": {"type": "command", "command": "luma-hud render"}}`)
	out, code := s.run("doctor")
	if code != exitRefused || !strings.Contains(out, "not on PATH, so Claude Code cannot run it") {
		t.Errorf("exit %d: %s", code, out)
	}
}

func TestDoctorColorsOnlyATerminal(t *testing.T) {
	t.Parallel()
	var plainOut bytes.Buffer
	writeDoctor(&plainOut, []checkResult{{name: "status line", status: checkOK, detail: "Luma HUD"}}, 0, 0, false)
	if strings.Contains(plainOut.String(), "\x1b[") {
		t.Errorf("color without a terminal: %q", plainOut.String())
	}
	var colored bytes.Buffer
	writeDoctor(&colored, []checkResult{{name: "status line", status: checkProblem, detail: "not set up", fix: "luma-hud install"}}, 1, 0, true)
	if !strings.Contains(colored.String(), "\x1b[31m[problem]\x1b[0m") {
		t.Errorf("no red [problem]: %q", colored.String())
	}
}

// TestInstallTheSkill checks install adds the hud skill and the allow rule,
// --no-skill leaves both out, an upgrade rewrites a changed skill, doctor
// warns on one, and uninstall takes out only what install added.
func TestInstallTheSkill(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	skill := filepath.Join(s.home, ".claude", "skills", "hud", "SKILL.md")

	if out, code := s.run("install", "--no-skill"); code != exitOK || strings.Contains(out, "hud skill") {
		t.Fatalf("--no-skill: exit %d: %s", code, out)
	}
	if _, err := os.Stat(skill); err == nil {
		t.Fatal("--no-skill wrote the skill")
	}

	out, code := s.run("install")
	if code != exitOK || !strings.Contains(out, "in ~/.claude/skills/hud, added") || !strings.Contains(out, "Bash(luma-hud *)") {
		t.Fatalf("install: exit %d: %s", code, out)
	}
	if !strings.Contains(s.read(skill), "name: hud") {
		t.Error("the skill was not written")
	}

	s.write(skill, "an older skill\n")
	if out, _ := s.run("doctor"); !strings.Contains(out, "is from another version of luma-hud") {
		t.Errorf("doctor did not warn:\n%s", out)
	}
	if out, _ := s.run("install"); !strings.Contains(out, "updated") {
		t.Errorf("an upgrade did not rewrite the skill:\n%s", out)
	}
	if out, _ := s.run("doctor"); !regexpMatch(`\[ok\]\s+hud skill`, out) {
		t.Errorf("doctor after install:\n%s", out)
	}

	if _, code := s.run("uninstall"); code != exitOK {
		t.Fatal("uninstall failed")
	}
	if _, err := os.Stat(skill); err == nil {
		t.Error("uninstall left the skill")
	}
	if strings.Contains(s.read(s.userSettings()), "luma-hud") {
		t.Errorf("uninstall left the allow rule:\n%s", s.read(s.userSettings()))
	}
}

// TestUninstallKeepsAPersonsRule checks an allow rule the person wrote
// themselves stays after uninstall.
func TestUninstallKeepsAPersonsRule(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.userSettings(), `{"permissions": {"allow": ["Bash(luma-hud *)"]}}`)
	if _, code := s.run("install"); code != exitOK {
		t.Fatal("install failed")
	}
	if _, code := s.run("uninstall"); code != exitOK {
		t.Fatal("uninstall failed")
	}
	if !strings.Contains(s.read(s.userSettings()), "Bash(luma-hud *)") {
		t.Error("uninstall took out a rule the person wrote")
	}
}

// TestInstallLeavesALinkedSkill checks install never writes through a
// maintainer's link to their clone's skill (scripts/dev-install), and
// uninstall leaves it.
func TestInstallLeavesALinkedSkill(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	clone := filepath.Join(s.project, "skills", "hud")
	s.write(filepath.Join(clone, "SKILL.md"), "the clone's own skill\n")
	link := filepath.Join(s.home, ".claude", "skills", "hud")
	if err := os.MkdirAll(filepath.Dir(link), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(clone, link); err != nil {
		t.Fatal(err)
	}
	out, code := s.run("install")
	if code != exitOK || !strings.Contains(out, "left as it is") {
		t.Fatalf("install: exit %d: %s", code, out)
	}
	if got := s.read(filepath.Join(clone, "SKILL.md")); got != "the clone's own skill\n" {
		t.Errorf("install wrote through the link: %q", got)
	}
	if out, _ := s.run("doctor"); !regexpMatch(`\[ok\]\s+hud skill\s+~/.claude/skills/hud, linked to`, out) {
		t.Errorf("doctor:\n%s", out)
	}
	if _, code := s.run("uninstall"); code != exitOK {
		t.Fatal("uninstall failed")
	}
	if _, err := os.Lstat(link); err != nil {
		t.Error("uninstall removed the link")
	}
}
