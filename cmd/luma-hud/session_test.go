package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func (s sandbox) sessionFile(id string) string {
	return filepath.Join(s.home, "state", "luma", "luma-hud", "sessions", "claude-code", id+".toml")
}

func (s sandbox) lastUpdateFile(id string) string {
	return filepath.Join(s.home, ".cache", "luma", "luma-hud", "sessions", "claude-code", id+".json")
}

// seen writes the last update render would keep for a session, with its
// project and transcript, and the transcript.
func (s sandbox) seen(id string) string {
	s.t.Helper()
	transcript := filepath.Join(s.home, ".claude", "projects", "p", id+".jsonl")
	s.write(transcript, "{}\n")
	input, err := json.Marshal(map[string]any{
		"session_id":      id,
		"transcript_path": transcript,
		"workspace":       map[string]string{"project_dir": s.project},
	})
	if err != nil {
		s.t.Fatal(err)
	}
	data, err := json.Marshal(lastUpdate{Input: input, Columns: 80})
	if err != nil {
		s.t.Fatal(err)
	}
	s.write(s.lastUpdateFile(id), string(data))
	return transcript
}

// age sets a file's modified time back, so which file is newer never rests
// on the clock's resolution.
func (s sandbox) age(file string, by time.Duration) {
	s.t.Helper()
	t := time.Now().Add(-by)
	if err := os.Chtimes(file, t, t); err != nil {
		s.t.Fatal(err)
	}
}

// TestSessionChanges checks one-session changes (agent-interface/plan.md,
// choices 1 and 2): kept in the session's own file, used while it is the
// newer, set aside whole once config.toml changes, and started fresh after.
func TestSessionChanges(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	transcript := s.seen("s1")

	out, code := s.run("set", "--session", "s1", "usage.five_hour.show", "never")
	want := "set  usage.five_hour.show = never\n  this session only, ~/state/luma/luma-hud/sessions/claude-code/s1.toml\n  was always, the default\n"
	if code != exitOK || out != want {
		t.Fatalf("exit %d\n%s\nwant\n%s", code, out, want)
	}
	own := s.read(s.sessionFile("s1"))
	for _, line := range []string{"# project: " + s.project, "# transcript: " + transcript, "show = \"never\""} {
		if !strings.Contains(own, line) {
			t.Errorf("the session's file lacks %q:\n%s", line, own)
		}
	}
	if out, _ := s.run("settings", "--session", "s1"); !strings.Contains(out, "usage.five_hour.show") || !regexpMatch(`usage\.five_hour\.show\s+never\s+this session`, out) {
		t.Errorf("settings --session:\n%s", out)
	}
	if out, _ := s.run("settings"); !regexpMatch(`usage\.five_hour\.show\s+always\s+default`, out) {
		t.Errorf("settings, every session:\n%s", out)
	}

	// A change everywhere, later, sets the session's changes aside.
	s.age(s.sessionFile("s1"), time.Hour)
	if _, code := s.run("set", "cost.session.warn_over", "5"); code != exitOK {
		t.Fatal("set everywhere failed")
	}
	if out, _ := s.run("settings", "--session", "s1"); !regexpMatch(`usage\.five_hour\.show\s+always\s+default`, out) {
		t.Errorf("after a change everywhere, the session's change still applies:\n%s", out)
	}

	// A session change after that starts the file fresh.
	if _, code := s.run("set", "--session", "s1", "git.branch.max_length", "30"); code != exitOK {
		t.Fatal("set --session failed")
	}
	own = s.read(s.sessionFile("s1"))
	if strings.Contains(own, "five_hour") || !strings.Contains(own, "max_length = 30") {
		t.Errorf("the session's file was not started fresh:\n%s", own)
	}

	// Unset removes the session's own change only.
	out, code = s.run("unset", "--session", "s1", "git.branch.max_length")
	if code != exitOK || !strings.Contains(out, "now 50, the default") {
		t.Errorf("unset --session: exit %d\n%s", code, out)
	}
}

// TestSessionRefusals checks what set --session will not do.
func TestSessionRefusals(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"set", "--session", "s1", "debug.for", "2h"},
			"debug.for is about Luma HUD itself, not one session's line\n  set it for every session: luma-hud set debug.for 2h\n"},
		{[]string{"set", "--session", "../x", "git.branch.max_length", "30"},
			"\"../x\" is not a session id\n  Claude Code gives one to each session, such as 4f2a91c0-…\n"},
	}
	for _, tt := range tests {
		out, code := s.run(tt.args...)
		if code != exitCouldNt || out != tt.want {
			t.Errorf("%v: exit %d\n%s\nwant\n%s", tt.args, code, out, tt.want)
		}
	}
}

// TestSweepSessions checks a session's files are removed once its
// transcript is gone, or with none to go by after session.keep_for, by
// the commands a person runs (choice 3).
func TestSweepSessions(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.seen("live")
	gone := s.seen("gone")
	for _, id := range []string{"live", "gone"} {
		if _, code := s.run("set", "--session", id, "cost.session.show", "never"); code != exitOK {
			t.Fatalf("set --session %s failed", id)
		}
	}
	// Claude Code removes the transcript of a session it no longer keeps.
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	// The sandbox's clock is fixedNow, so these are timed from it.
	s.write(s.sessionFile("old"), "[cost.session]\nshow = \"never\"\n")
	s.write(s.sessionFile("recent"), "[cost.session]\nshow = \"never\"\n")
	for file, at := range map[string]time.Time{
		s.sessionFile("old"):    fixedNow().Add(-31 * 24 * time.Hour),
		s.sessionFile("recent"): fixedNow().Add(-time.Hour),
	} {
		if err := os.Chtimes(file, at, at); err != nil {
			t.Fatal(err)
		}
	}

	s.run("settings")
	for id, kept := range map[string]bool{"live": true, "gone": false, "old": false, "recent": true} {
		_, err := os.Stat(s.sessionFile(id))
		if kept != (err == nil) {
			t.Errorf("%s: kept %v, want %v", id, err == nil, kept)
		}
	}
	if _, err := os.Stat(s.lastUpdateFile("gone")); err == nil {
		t.Error("gone: its last update was kept")
	}
}

func regexpMatch(pattern, s string) bool { return regexp.MustCompile(pattern).MatchString(s) }

// TestRenderUsesTheSession checks render layers a session's own changes on
// that session's line, and on no other.
func TestRenderUsesTheSession(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.write(s.sessionFile("s1"), "[usage.five_hour]\nshow = \"never\"\n")
	draw := func(id string) string {
		in, err := os.ReadFile(filepath.Join("..", "..", "testdata", "claudecode", "standard.json"))
		if err != nil {
			t.Fatal(err)
		}
		in = bytes.Replace(in, []byte(`"fixture"`), []byte(`"`+id+`"`), 1)
		var out bytes.Buffer
		run([]string{"render"}, env{
			stdin:  bytes.NewReader(in),
			stdout: &out,
			stderr: &bytes.Buffer{},
			getenv: func(k string) string {
				switch k {
				case "HOME":
					return s.home
				case "XDG_STATE_HOME":
					return filepath.Join(s.home, "state")
				case "NO_COLOR":
					return "1"
				}
				return ""
			},
			now: fixedNow,
		})
		return strings.TrimSpace(out.String())
	}
	if got := draw("s1"); strings.Contains(got, "5h") {
		t.Errorf("s1 = %q, want no five-hour window", got)
	}
	if got := draw("s2"); !strings.Contains(got, "5h 37%") {
		t.Errorf("s2 = %q, want the five-hour window", got)
	}
}
