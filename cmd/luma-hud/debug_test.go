package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// runAt runs a command in the sandbox at a given time, with the harness
// snapshot on stdin.
func (s sandbox) runAt(now time.Time, stdin string, args ...string) (string, int) {
	s.t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, env{
		stdin:  strings.NewReader(stdin),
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
			case "NO_COLOR":
				return "1"
			}
			return ""
		},
		now:        func() time.Time { return now },
		getwd:      func() (string, error) { return s.project, nil },
		executable: func() (string, error) { return filepath.Join(s.path, "luma-hud"), nil },
	})
	return out.String() + errOut.String(), code
}

func (s sandbox) logDir() string { return filepath.Join(s.home, "state", "luma", "luma-hud", "log") }

// fixture reads a harness snapshot from testdata.
func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(os.DirFS(filepath.Join("..", "..", "testdata", "claudecode")), name+".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDebugOnStatusOff(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	now := fixedNow()

	out, code := s.runAt(now, "", "debug", "status")
	want := "Debugging is off\n\nTurn it on with:\n  luma-hud debug on\n"
	if code != exitOK || out != want {
		t.Errorf("status before: exit %d\ngot  %q\nwant %q", code, out, want)
	}

	out, code = s.runAt(now, "", "debug", "on")
	want = "Debugging is on, until 13:00\n  logging to ~/state/luma/luma-hud/log/\n"
	if code != exitOK || out != want {
		t.Errorf("on: exit %d\ngot  %q\nwant %q", code, out, want)
	}

	out, _ = s.runAt(now.Add(time.Minute), "", "debug", "status")
	want = "Debugging is on, until 13:00\n  logging to ~/state/luma/luma-hud/log/\n  no updates logged yet\n"
	if out != want {
		t.Errorf("status on:\ngot  %q\nwant %q", out, want)
	}

	out, code = s.runAt(now.Add(2*time.Minute), "", "debug", "off")
	want = "Debugging is off\n  the log is in ~/state/luma/luma-hud/log/\n"
	if code != exitOK || out != want {
		t.Errorf("off: exit %d\ngot  %q\nwant %q", code, out, want)
	}

	out, _ = s.runAt(now.Add(3*time.Minute), "", "debug", "status")
	want = "Debugging is off, since 12:02\n\nTurn it on with:\n  luma-hud debug on\n"
	if out != want {
		t.Errorf("status after:\ngot  %q\nwant %q", out, want)
	}
}

func TestDebugForAndUntilOff(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	now := fixedNow()
	if out, _ := s.runAt(now, "", "debug", "on", "--for", "2d"); !strings.HasPrefix(out, "Debugging is on, until Jan 3 12:00\n") {
		t.Errorf("--for 2d: %q", out)
	}
	if out, _ := s.runAt(now, "", "debug", "on", "--for", "90m"); !strings.HasPrefix(out, "Debugging is on, until 13:30\n") {
		t.Errorf("--for 90m: %q", out)
	}
	out, _ := s.runAt(now, "", "debug", "on", "--until-off")
	if !strings.HasPrefix(out, "Debugging is on, until you turn it off\n") || !strings.Contains(out, "luma-hud debug off") {
		t.Errorf("--until-off: %q", out)
	}
	if out, _ := s.runAt(now.Add(30*24*time.Hour), "", "debug", "status"); !strings.HasPrefix(out, "Debugging is on, until you turn it off\n") {
		t.Errorf("--until-off a month later: %q", out)
	}
	for _, args := range [][]string{
		{"debug", "on", "--for", "soon"},
		{"debug", "on", "--for", "0s"},
		{"debug", "on", "--for", "1h", "--until-off"},
	} {
		if out, code := s.runAt(now, "", args...); code != exitCouldNt {
			t.Errorf("%v should refuse: exit %d: %s", args, code, out)
		}
	}
}

func TestRenderLogsOnlyWhileDebugIsOn(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	now := fixedNow()
	snap := fixture(t, "standard")

	if _, code := s.runAt(now, snap, "render"); code != exitOK {
		t.Fatal("render failed")
	}
	if _, err := os.Stat(s.logDir()); !os.IsNotExist(err) {
		t.Fatalf("render logged with debugging off: %v", err)
	}

	s.runAt(now, "", "debug", "on")
	out, _ := s.runAt(now.Add(time.Second), snap, "render")
	if out != "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%\n" {
		t.Errorf("debug mode changed the line: %q", out)
	}
	data, err := os.ReadFile(filepath.Join(s.logDir(), "fixture.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var l debugLine
	if err := json.Unmarshal(bytes.TrimSpace(data), &l); err != nil {
		t.Fatal(err)
	}
	if l.Level != "debug" || l.Msg != "update" || l.SessionID != "fixture" ||
		l.Composite != "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%" ||
		l.Segments["cost.session"] != "hidden" || l.Segments["usage.five_hour"] != "37%" ||
		l.Segments["context.tokens"] != "84K (warn)" || l.Segments["context.percent"] != "hidden: set to never" || l.Segments["git.label"] != "hidden: set to never" ||
		!l.Normalized.UsageWindows || !strings.Contains(string(l.HarnessSnapshot), `"session_id":"fixture"`) {
		t.Errorf("log line: %s", data)
	}

	out, _ = s.runAt(now.Add(time.Minute), "", "debug", "status")
	if !strings.Contains(out, "  12:00:01  Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%\n            usage windows: yes, context: known, 84000 tokens, cost: $1.84\n") {
		t.Errorf("status should show the update:\n%s", out)
	}

	// An hour later debug mode has ended, and nothing more is logged.
	s.runAt(now.Add(time.Hour+time.Second), snap, "render")
	after, _ := os.ReadFile(filepath.Join(s.logDir(), "fixture.jsonl"))
	if !bytes.Equal(after, data) {
		t.Errorf("render logged after debug mode expired")
	}
}

func TestRenderLogsWhatItCouldNotRead(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	now := fixedNow()
	s.runAt(now, "", "debug", "on")
	if out, _ := s.runAt(now, "not json", "render"); out != "[Error] run: luma-hud doctor\n" {
		t.Errorf("line: %q", out)
	}
	data, err := os.ReadFile(filepath.Join(s.logDir(), "unknown.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"harness_snapshot_text":"not json"`) || !strings.Contains(string(data), `"composite":"[Error] run: luma-hud doctor"`) {
		t.Errorf("log line: %s", data)
	}
}

func TestPruneLogRemovesOldestPastLimit(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	base := fixedNow()
	for i, name := range []string{"a.1.jsonl", "a.jsonl", "b.jsonl", "c.jsonl"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, bytes.Repeat([]byte("x"), 40), 0o600); err != nil {
			t.Fatal(err)
		}
		at := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if err := pruneLog(dir, 100); err != nil {
		t.Fatal(err)
	}
	var left []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if got := strings.Join(left, " "); got != "b.jsonl c.jsonl" {
		t.Errorf("left %q, want the two newest", got)
	}
}

func TestNextRotationAndLogName(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, name := range []string{"s.jsonl", "s.1.jsonl", "s.4.jsonl", "other.9.jsonl"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := nextRotation(dir, "s"); got != 5 {
		t.Errorf("nextRotation = %d, want 5", got)
	}
	for in, want := range map[string]string{"": "unknown", "abc-123_X": "abc-123_X", "../etc/x": "___etc_x"} {
		if got := logName(in); got != want {
			t.Errorf("logName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRenderRotatesAtTheFileLimit(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	now := fixedNow()
	s.runAt(now, "", "debug", "on")
	if err := os.MkdirAll(s.logDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(s.logDir(), "fixture.jsonl")
	if err := os.WriteFile(full, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(full, (100<<20)/10); err != nil {
		t.Fatal(err)
	}
	s.runAt(now, fixture(t, "standard"), "render")
	if _, err := os.Stat(filepath.Join(s.logDir(), "fixture.1.jsonl")); err != nil {
		t.Errorf("a full file should rotate to fixture.1.jsonl: %v", err)
	}
	if _, err := os.Stat(full); !os.IsNotExist(err) {
		t.Errorf("the next update should start a new file, not reuse it: %v", err)
	}
}

func TestDebugHelp(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	out, code := s.run("debug")
	want := "Log every update Claude Code sends, to find a bug\n\nUSAGE\n  luma-hud debug [flags]\n\nCOMMANDS\n" +
		"  on                Log every update, for an hour unless told otherwise\n" +
		"  off               Stop logging, keeping what was logged\n" +
		"  status            Whether debugging is on, and the last few updates\n"
	if code != exitOK || !strings.HasPrefix(out, want) {
		t.Errorf("exit %d\ngot  %q\nwant %q", code, out, want)
	}
	if out, _ := s.run("--help"); !strings.Contains(out, "\nDEBUGGING\n  debug             Log every update Claude Code sends, to find a bug\n") {
		t.Errorf("root help should list debug:\n%s", out)
	}
}
