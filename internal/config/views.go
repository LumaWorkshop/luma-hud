package config

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// PresetPrefix names a preset itself, whether or not a person's view of
// the same name takes its place (glossary, Preset).
const PresetPrefix = "preset:"

// DefaultView is the view in effect when none is loaded, and where a view
// gone falls back to.
const DefaultView = "balanced"

// viewName is what a view's name may be (docs/design/views/plan.md,
// choice 4): lowercase letters, digits, hyphens and underscores, starting
// with a letter, at most 32 characters.
var viewName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// ValidViewName reports whether name can be a person's view's name.
func ValidViewName(name string) bool { return viewName.MatchString(name) }

// ViewsDir is where a person's views are saved: views/ beside config.toml
// (docs/design/views/research.md, V5).
func ViewsDir(getenv func(string) string) (string, error) {
	file, err := File(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(file), "views"), nil
}

// ViewFile is the file of a person's view of that name.
func ViewFile(getenv func(string) string, name string) (string, error) {
	if !ValidViewName(name) {
		return "", fmt.Errorf("%q is not a view's name", name)
	}
	dir, err := ViewsDir(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name+".toml"), nil
}

// globalKeys are the settings no view holds: about a person's terminal and
// eyes, the models, or Luma HUD itself. A view never changes them
// (docs/design/views/plan.md, choice 1).
func globalKeys() []string {
	return []string{
		"layout.separator.default", "style.scheme", "log.max_size", "debug.for",
		"session.keep_for", "layout.preferred_line_max", "effort_expensive_from",
		"context.gauge.cells", "git.label.style", "view.active", "view.unsaved_changes",
	}
}

// IsViewKey reports whether a view holds the setting key: each segment's
// settings and thresholds, the facets off, the segment groups' layout,
// and a view's own line max; never a global setting nor a per-model one.
func IsViewKey(key string) bool {
	if strings.HasPrefix(key, "models.") {
		return false
	}
	for _, g := range globalKeys() {
		if key == g {
			return false
		}
	}
	_, _, err := Lookup(key)
	return err == nil
}

// View is the view in effect, as resolving the settings found it.
type View struct {
	// Name is the view in effect: a person's view, or a preset.
	Name string
	// Preset is true when the preset itself is in effect, followed.
	Preset bool
	// Session is true when it was loaded for this session only.
	Session bool
	// Missing names a view view.active asked for that does not exist, so
	// the default is in effect instead; empty when none is missing.
	Missing string
	// Values are the settings the view sets, by key; others take their
	// defaults.
	Values map[string]string
	// Unsaved are the view's keys set since, in config.toml or the
	// session's own file, to a value the view does not have.
	Unsaved []string
}

// loadView finds the view a name means: a person's view of that name,
// else the preset, and preset:<name> always the preset.
func loadView(getenv func(string) string, name string) (View, []Problem) {
	if p, ok := strings.CutPrefix(name, PresetPrefix); ok {
		if preset, ok := PresetNamed(p); ok {
			return View{Name: name, Preset: true, Values: preset.Values}, nil
		}
		return View{}, nil
	}
	if file, err := ViewFile(getenv, name); err == nil {
		values, problems := ReadView(file)
		if values != nil {
			return View{Name: name, Values: values}, problems
		}
	}
	if preset, ok := PresetNamed(name); ok {
		return View{Name: name, Preset: true, Values: preset.Values}, nil
	}
	return View{}, nil
}

// ReadView reads a view's file: its settings, by key, leaving out the
// [luma-hud] table and any key a view does not hold. A missing file holds
// nothing, nil.
func ReadView(path string) (map[string]string, []Problem) {
	written, problems := ReadFile(path)
	if written == nil && problems == nil {
		return nil, nil
	}
	values := map[string]string{}
	for k, w := range written {
		if IsViewKey(k) {
			values[k] = w
		}
	}
	var kept []Problem
	for _, p := range problems {
		if !strings.HasPrefix(p.Key, "luma-hud.") {
			p.Msg = "view " + strings.TrimSuffix(filepath.Base(path), ".toml") + ": " + p.Msg
			kept = append(kept, p)
		}
	}
	return values, kept
}

// FromView is the source of a value a view in effect set, as luma-hud
// settings shows it: "view reviewing", or "preset balanced".
func FromView(v View) Source {
	if v.Preset {
		return Source("preset " + strings.TrimPrefix(v.Name, PresetPrefix))
	}
	return Source("view " + v.Name)
}
