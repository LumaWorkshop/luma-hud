package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// home is a throwaway config folder, with files written into it.
type home struct {
	t   *testing.T
	dir string
}

func newHome(t *testing.T) home {
	t.Helper()
	return home{t: t, dir: t.TempDir()}
}

func (h home) getenv(k string) string {
	switch k {
	case "XDG_CONFIG_HOME":
		return filepath.Join(h.dir, "config")
	case "XDG_STATE_HOME":
		return filepath.Join(h.dir, "state")
	}
	return ""
}

func (h home) write(rel, text string) string {
	h.t.Helper()
	file := filepath.Join(h.dir, rel)
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		h.t.Fatal(err)
	}
	return file
}

const configToml = "config/luma/luma-hud/config.toml"

// TestViewLayer checks the view in effect sits between the defaults and
// config.toml (docs/design/views/research.md, How a view is used).
func TestViewLayer(t *testing.T) {
	t.Parallel()
	t.Run("none loaded: the balanced preset", func(t *testing.T) {
		t.Parallel()
		r := ResolveFor(newHome(t).getenv, "")
		if r.View.Name != "balanced" || !r.View.Preset || r.View.Missing != "" {
			t.Errorf("view %+v", r.View)
		}
	})
	t.Run("a preset followed", func(t *testing.T) {
		t.Parallel()
		h := newHome(t)
		h.write(configToml, "[view]\nactive = \"minimal\"\n")
		r := ResolveFor(h.getenv, "")
		if v := r.Values["context.gauge.show"]; v.Written != "never" || v.From != "preset minimal" {
			t.Errorf("context.gauge.show = %+v", v)
		}
	})
	t.Run("a person's view takes a preset's place", func(t *testing.T) {
		t.Parallel()
		h := newHome(t)
		h.write(configToml, "[view]\nactive = \"minimal\"\n")
		h.write("config/luma/luma-hud/views/minimal.toml", "[luma-hud]\nversion = \"v0.6.0\"\n\n[context.gauge]\nshow = \"always\"\n")
		r := ResolveFor(h.getenv, "")
		if v := r.Values["context.gauge.show"]; v.Written != "always" || v.From != "view minimal" || r.View.Preset {
			t.Errorf("context.gauge.show = %+v, view %+v", v, r.View)
		}
		if len(r.Problems) != 0 {
			t.Errorf("problems: %v", r.Problems)
		}
	})
	t.Run("preset:<name> always the preset", func(t *testing.T) {
		t.Parallel()
		h := newHome(t)
		h.write(configToml, "[view]\nactive = \"preset:minimal\"\n")
		h.write("config/luma/luma-hud/views/minimal.toml", "[context.gauge]\nshow = \"always\"\n")
		r := ResolveFor(h.getenv, "")
		if v := r.Values["context.gauge.show"]; v.Written != "never" || !r.View.Preset {
			t.Errorf("context.gauge.show = %+v", v)
		}
	})
	t.Run("a view gone falls back to balanced", func(t *testing.T) {
		t.Parallel()
		h := newHome(t)
		h.write(configToml, "[view]\nactive = \"reviewing\"\n")
		r := ResolveFor(h.getenv, "")
		if r.View.Name != "balanced" || r.View.Missing != "reviewing" {
			t.Errorf("view %+v", r.View)
		}
	})
	t.Run("a view's own line max, smaller too", func(t *testing.T) {
		t.Parallel()
		h := newHome(t)
		h.write(configToml, "[view]\nactive = \"tight\"\n\n[layout]\npreferred_line_max = 2\n")
		h.write("config/luma/luma-hud/views/tight.toml", "[layout]\nline_max = 1\n")
		if got := ResolveFor(h.getenv, "").Settings.PreferredLineMax; got != 1 {
			t.Errorf("line max %d, want the view's 1", got)
		}
	})
	t.Run("detailed's own line max over a preferred 1", func(t *testing.T) {
		t.Parallel()
		h := newHome(t)
		h.write(configToml, "[view]\nactive = \"detailed\"\n")
		if got := ResolveFor(h.getenv, "").Settings.PreferredLineMax; got != 2 {
			t.Errorf("line max %d, want detailed's 2", got)
		}
	})
	t.Run("a session's own view", func(t *testing.T) {
		t.Parallel()
		h := newHome(t)
		cfg := h.write(configToml, "[view]\nactive = \"minimal\"\n")
		old := time.Now().Add(-time.Hour)
		if err := os.Chtimes(cfg, old, old); err != nil {
			t.Fatal(err)
		}
		h.write("state/luma/luma-hud/sessions/claude-code/s1.toml", "[view]\nactive = \"detailed\"\n")
		r := ResolveFor(h.getenv, "s1")
		if r.View.Name != "detailed" || !r.View.Session {
			t.Errorf("view %+v", r.View)
		}
	})
}

// TestUnsaved checks a view key set since to a value the view does not
// have is an unsaved change, and a global setting never is.
func TestUnsaved(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.write(configToml, "[view]\nactive = \"minimal\"\n\n[context.gauge]\nshow = \"never\"\n\n[cost.session]\nshow = \"never\"\n\n[layout.separator]\ndefault = \"·\"\n")
	r := ResolveFor(h.getenv, "")
	// The gauge is never in minimal already, and the separator is global.
	if !slices.Equal(r.View.Unsaved, []string{"cost.session.show"}) {
		t.Errorf("unsaved %v", r.View.Unsaved)
	}
}

// TestViewKeys checks the line between view keys and global ones.
func TestViewKeys(t *testing.T) {
	t.Parallel()
	for key, want := range map[string]bool{
		"cost.session.show": true, "context.thresholds.warn_margin": true, "git.disabled": true,
		"group.git_overview.starts_from_line": true, "layout.line_max": true,
		"layout.separator.default": false, "style.scheme": false, "layout.preferred_line_max": false,
		"context.gauge.cells": false, "models.claude-sonnet.effort_expensive_from": false,
		"view.active": false, "debug.for": false, "no.such.key": false,
	} {
		if got := IsViewKey(key); got != want {
			t.Errorf("IsViewKey(%s) = %v, want %v", key, got, want)
		}
	}
	for name, want := range map[string]bool{"reviewing": true, "late_night": true, "pairing-2": true, "Reviewing": false, "2fast": false, "preset:minimal": false, "": false} {
		if got := ValidViewName(name); got != want {
			t.Errorf("ValidViewName(%q) = %v, want %v", name, got, want)
		}
	}
}
