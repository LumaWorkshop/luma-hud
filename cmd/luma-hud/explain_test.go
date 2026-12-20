package main

import (
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/collect"
)

// TestLabels checks the anatomy: carets under each piece, then a line down
// to its name, on one and two lines; numbers and a key from three.
func TestLabels(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), &collect.Git{Known: true, Branch: "main", Dirty: collect.Clean})
	out, _ := s.run("print", "--frozen", "--labels")
	want := "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37% | main\n" +
		"^^^^^^^^ ^^^^^^ ^^^^^^^^ ^^^ ^^^^   ^^ ^^^   ^^^^\n" +
		"│        │      │        │   │      │  │     └ branch\n" +
		"│        │      │        │   │      │  └ five-hour usage\n" +
		"│        │      │        │   │      └ five-hour label\n" +
		"│        │      │        │   └ where Claude Code compacts\n" +
		"│        │      │        └ context used\n" +
		"│        │      └ context gauge\n" +
		"│        └ effort\n" +
		"└ model\n"
	if !strings.HasPrefix(out, want) {
		t.Errorf("one line:\n%s\nwant\n%s", out, want)
	}
	out, _ = s.run("print", "--frozen", "--labels", "--columns", "24")
	for _, line := range []string{"Opus 4.5 (high)\n^^^^^^^^ ^^^^^^\n1        2\n", "5h 37% | main\n^^ ^^^   ^^^^\n6  7     8\n", " 1  model\n", " 8  branch\n"} {
		if !strings.Contains(out, line) {
			t.Errorf("three lines lack %q:\n%s", line, out)
		}
	}
}

// TestGiven checks --given lays a value over the update's data: a long
// branch cut as git_overview's design says, keeping its key.
func TestGiven(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), nil)
	out, code := s.run("print", "--given", "git.branch=feature/PROJ-1234-fix-the-login-page-when-the-session-expires-early")
	if code != exitOK || !strings.Contains(out, "PROJ-1234") || !strings.Contains(out, "…") {
		t.Errorf("exit %d: %s", code, out)
	}
	out, code = s.run("print", "--given", "usage.five_hour_label=9h")
	if code != exitCouldNt || !strings.Contains(out, "--given cannot take usage.five_hour_label") {
		t.Errorf("a label given: exit %d: %s", code, out)
	}
}

// TestExplain checks explain tells why a piece is colored, what is hidden
// and when it shows, and what comes next, with the numbers once.
func TestExplain(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), nil)
	out, code := s.run("explain", "--frozen", "--given", "context.tokens=100K")
	for _, want := range []string{
		"group.context_overview\n",
		"It is warning (amber): close enough to compaction",
		"Next, it turns critical (red)",
		"Warning starts under 100K left, critical under 40K.",
	} {
		if code != exitOK || !strings.Contains(out, want) {
			t.Errorf("explain lacks %q: exit %d\n%s", want, code, out)
		}
	}
	if strings.Count(out, "Right now:") != 1 {
		t.Errorf("the numbers told more than once:\n%s", out)
	}
	out, _ = s.run("explain", "--frozen", "--all")
	if !strings.Contains(out, "Model: the Claude model this session is using.") {
		t.Errorf("--all lacks the model:\n%s", out)
	}
	out, code = s.run("explain", "nope")
	if code != exitCouldNt || !strings.HasPrefix(out, "No segment is called nope") {
		t.Errorf("an unknown segment: exit %d: %s", code, out)
	}
}

// TestSegmentsAndFilters checks segments lists every segment by facet, and
// --filter narrows it and settings alike.
func TestSegmentsAndFilters(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	out, code := s.run("segments")
	if code != exitOK || !strings.Contains(out, "MODEL\n") || !strings.Contains(out, "GIT\n") {
		t.Errorf("segments: exit %d\n%s", code, out)
	}
	out, _ = s.run("segments", "--filter", "facet=git")
	if strings.Contains(out, "MODEL") || !strings.Contains(out, "git.branch") {
		t.Errorf("segments --filter facet=git:\n%s", out)
	}
	out, _ = s.run("settings", "--filter", "facet=usage")
	if strings.Contains(out, "git.") || !strings.Contains(out, "usage.five_hour.show") || !strings.Contains(out, "group.usage_overview.starts_from_line") {
		t.Errorf("settings --filter facet=usage:\n%s", out)
	}
	out, code = s.run("segments", "--filter", "git")
	if code != exitCouldNt || !strings.HasPrefix(out, "--filter takes facet=") {
		t.Errorf("a filter without facet=: exit %d: %s", code, out)
	}
}
