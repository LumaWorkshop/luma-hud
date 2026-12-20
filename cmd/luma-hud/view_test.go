package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/config"
)

func (s sandbox) viewFile(name string) string {
	return filepath.Join(s.home, ".config", "luma", "luma-hud", "views", name+".toml")
}

// TestViews checks hud view end to end: list, save, load, a preset's place
// taken, and delete (docs/design/views/plan.md, slice 5).
func TestViews(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	steps := []struct {
		args []string
		code int
		want string // the start of what it prints
	}{
		{[]string{"view", "list"}, exitOK, "balanced (preset)  ← in effect\nminimal (preset)\ndetailed (preset)\n"},
		{[]string{"set", "cost.session.show", "never"}, exitOK, "set  cost.session.show = never"},
		{[]string{"view", "list"}, exitOK, "balanced* (preset)  ← in effect\n"},
		{[]string{"view", "save"}, exitRefused, "balanced is a preset: give your view a name, or take its place"},
		{[]string{"view", "save", "Reviewing"}, exitCouldNt, "\"Reviewing\" cannot be a view's name"},
		{[]string{"view", "save", "reviewing"}, exitOK, "Saved reviewing\n"},
		{[]string{"view", "list"}, exitOK, "balanced (preset)\nminimal (preset)\ndetailed (preset)\nreviewing  ← in effect\n"},
		{[]string{"view", "load", "minimal"}, exitOK, "Loaded minimal (preset)\n"},
		{[]string{"view", "save", "minimal"}, exitRefused, "minimal is a preset\n"},
		{[]string{"view", "save", "minimal", "--overwrite"}, exitOK, "Saved minimal\n"},
		{[]string{"view", "save", "reviewing"}, exitRefused, "You have a view called reviewing already"},
		{[]string{"view", "list", "--all"}, exitOK, "balanced (preset)\ndetailed (preset)\nminimal  ← in effect\nreviewing\npreset:minimal (preset)\n"},
		{[]string{"view", "delete", "balanced"}, exitRefused, "balanced is a preset: it can't be deleted"},
		{[]string{"view", "delete", "nope"}, exitCouldNt, "You have no view called nope"},
		{[]string{"view", "delete", "minimal"}, exitOK, "Deleted minimal\n  it was in effect in ~/.config/luma/luma-hud/config.toml; now balanced (preset)\n"},
		{[]string{"view", "load", "nope"}, exitCouldNt, "No view is called nope"},
	}
	for _, st := range steps {
		out, code := s.run(st.args...)
		if code != st.code || !strings.HasPrefix(out, st.want) {
			t.Fatalf("%v: exit %d\n%s\nwant exit %d, starting\n%s", st.args, code, out, st.code, st.want)
		}
	}
	saved := s.read(s.viewFile("reviewing"))
	values, problems := config.ReadView(s.viewFile("reviewing"))
	if !strings.HasPrefix(saved, "[luma-hud]\nversion = ") || values["cost.session.show"] != "never" || len(problems) > 0 {
		t.Errorf("reviewing.toml, %v:\n%s", problems, saved)
	}
	// Every view key, and no global one.
	if _, ok := values["layout.separator.default"]; ok || len(values) < 60 {
		t.Errorf("reviewing.toml holds %d keys", len(values))
	}
}

// TestViewLoadUnsaved checks loading lists the unsaved changes it loses,
// and with view.unsaved_changes = ask refuses until --discard.
func TestViewLoadUnsaved(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.run("set", "cost.session.show", "never")
	out, code := s.run("view", "load", "minimal")
	if code != exitOK || !strings.Contains(out, "unsaved changes on balanced, not kept:\n    cost.session.show = never\n") {
		t.Errorf("load: exit %d\n%s", code, out)
	}
	s.run("set", "view.unsaved_changes", "ask")
	s.run("set", "cost.session.show", "always")
	out, code = s.run("view", "load", "detailed")
	if code != exitRefused || !strings.Contains(out, "minimal has unsaved changes: cost.session.show") {
		t.Errorf("load with ask: exit %d\n%s", code, out)
	}
	if out, code := s.run("view", "load", "detailed", "--discard"); code != exitOK {
		t.Errorf("load --discard: exit %d\n%s", code, out)
	}
	if strings.Contains(s.read(s.configFile()), "cost") {
		t.Errorf("the unsaved change is still in config.toml:\n%s", s.read(s.configFile()))
	}
}

// TestViewForASession checks a view loaded for one session leaves every
// other session's, and deleting it clears that session's choice too.
func TestViewForASession(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.seen("s1")
	s.run("view", "load", "minimal")
	s.age(s.configFile(), time.Hour)
	if out, code := s.run("view", "load", "detailed", "--session", "s1"); code != exitOK || !strings.Contains(out, "this session only") {
		t.Fatalf("load --session: exit %d\n%s", code, out)
	}
	if out, _ := s.run("view", "list", "--session", "s1"); !strings.Contains(out, "detailed (preset)  ← in effect") {
		t.Errorf("list --session:\n%s", out)
	}
	if out, _ := s.run("view", "list"); !strings.Contains(out, "minimal (preset)  ← in effect") {
		t.Errorf("list everywhere:\n%s", out)
	}
	s.run("view", "save", "mine", "--session", "s1")
	if _, code := s.run("view", "delete", "mine"); code != exitOK {
		t.Fatal("delete failed")
	}
	if strings.Contains(s.read(s.sessionFile("s1")), "mine") {
		t.Errorf("the session still names the deleted view:\n%s", s.read(s.sessionFile("s1")))
	}
	if _, err := os.Stat(s.viewFile("mine")); err == nil {
		t.Error("the view's file is still there")
	}
}

// TestPrintAView checks print --with view.active previews a view, its
// settings and all, changing nothing (V8).
func TestPrintAView(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), nil)
	out, code := s.run("print", "--with", "view.active=minimal")
	if code != exitOK || !strings.HasPrefix(out, "Opus 4.5 (high) 42%\n") {
		t.Errorf("print --with view.active=minimal: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(s.configFile()); err == nil {
		t.Error("print wrote config.toml")
	}
}

// TestDoctorView checks doctor names the view in effect, and warns when
// view.active names one that no longer exists.
func TestDoctorView(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	if out, _ := s.run("doctor"); !regexpMatch(`\[ok\]\s+view\s+balanced \(preset\)`, out) {
		t.Errorf("doctor:\n%s", out)
	}
	s.run("set", "view.active", "reviewing")
	if out, _ := s.run("doctor"); !strings.Contains(out, "view.active is reviewing, which doesn't exist; using balanced") {
		t.Errorf("doctor with a view gone:\n%s", out)
	}
}
