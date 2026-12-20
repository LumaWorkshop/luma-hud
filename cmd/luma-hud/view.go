package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/config"
)

// newViewCommand is luma-hud view: a person's views, and the presets, views
// built into Luma HUD (ADR-0018; docs/design/views/).
func newViewCommand(e env) *cobra.Command {
	c := &cobra.Command{
		Use:         "view",
		Short:       "List, load, save and delete views, presets among them",
		Annotations: map[string]string{"group": groupSettings, "order": "list load save delete"},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	var session string
	var all bool
	list := &cobra.Command{
		Use:   "list",
		Short: "List your views and the presets, marking the one in effect",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			sweepSessions(e)
			return listViews(e, c.OutOrStdout(), session, all)
		},
	}
	list.Flags().StringVar(&session, "session", "", "Mark the view in effect in this session, by its id")
	list.Flags().BoolVar(&all, "all", false, "Also list each preset a view of yours has taken the place of, as preset:<name>")

	var loadSession string
	var discard bool
	load := &cobra.Command{
		Use:   "load <name>",
		Short: "Load a view or a preset; preset:<name> is always the preset",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			sweepSessions(e)
			return loadView(e, c.OutOrStdout(), c.ErrOrStderr(), args[0], loadSession, discard)
		},
	}
	load.Flags().StringVar(&loadSession, "session", "", "Load it for this session only, by its id")
	load.Flags().BoolVar(&discard, "discard", false, "Load it even when view.unsaved_changes is ask, losing unsaved changes")

	var saveSession string
	var overwrite bool
	save := &cobra.Command{
		Use:   "save [name]",
		Short: "Save the settings in effect as a view: the one in effect, or a name",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			sweepSessions(e)
			name := ""
			if len(args) == 1 {
				name = args[0]
			}
			return saveView(e, c.OutOrStdout(), c.ErrOrStderr(), name, saveSession, overwrite)
		},
	}
	save.Flags().StringVar(&saveSession, "session", "", "Save this session's view, by its id")
	save.Flags().BoolVar(&overwrite, "overwrite", false, "Save over another view of yours, or take a preset's place")

	del := &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a view of yours; what pointed at it goes back to its default",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			sweepSessions(e)
			return deleteView(e, c.OutOrStdout(), c.ErrOrStderr(), args[0])
		},
	}
	c.AddCommand(list, load, save, del)
	return c
}

// ownViews are the names of a person's saved views, sorted.
func ownViews(e env) []string {
	dir, err := config.ViewsDir(e.getenv)
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ".toml"); ok && !entry.IsDir() && config.ValidViewName(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// listViews prints the presets, then a person's views, one a line: a
// preset marked (preset), one a view has taken the place of left out
// unless all, and the view in effect marked, with * for unsaved changes.
func listViews(e env, out io.Writer, session string, all bool) error {
	r := config.ResolveFor(e.getenv, session)
	own := ownViews(e)
	active := r.View.Name
	line := func(name, kind string) string {
		if name != active {
			return name + kind
		}
		if len(r.View.Unsaved) > 0 {
			name += "*"
		}
		return name + kind + "  ← in effect"
	}
	for _, p := range config.Presets() {
		if !slices.Contains(own, p.Name) {
			_, _ = fmt.Fprintln(out, line(p.Name, " (preset)"))
		}
	}
	for _, name := range own {
		_, _ = fmt.Fprintln(out, line(name, ""))
	}
	if all {
		for _, p := range config.Presets() {
			if slices.Contains(own, p.Name) {
				_, _ = fmt.Fprintln(out, line(config.PresetPrefix+p.Name, " (preset)"))
			}
		}
	}
	return nil
}

// viewExists reports whether name means a view: a person's, a preset's,
// or preset:<name>.
func viewExists(e env, name string) bool {
	if p, ok := strings.CutPrefix(name, config.PresetPrefix); ok {
		_, found := config.PresetNamed(p)
		return found
	}
	if _, ok := config.PresetNamed(name); ok {
		return true
	}
	return slices.Contains(ownViews(e), name)
}

// scopeTarget is the settings file a view command writes, and its text:
// config.toml, or with a session, the session's own file.
func scopeTarget(e env, w io.Writer, session string) (path, text, shown string, err error) {
	path, text, _, err = changeTarget(e, w, session)
	return path, text, where(e, path, session), err
}

// withoutViewKeys takes every key a view holds out of a settings file's
// text, so the view in effect shows as saved; it returns those it took,
// with their values.
func withoutViewKeys(text string) (string, map[string]string, error) {
	written, _ := config.Parse(text)
	taken := map[string]string{}
	for key, value := range written {
		if !config.IsViewKey(key) {
			continue
		}
		after, was, err := config.Unset(text, key)
		if err != nil {
			return text, nil, err
		}
		if was {
			text = after
			taken[key] = value
		}
	}
	return text, taken, nil
}

// setActive writes view.active into a settings file's text.
func setActive(text, name string) (string, error) {
	s, _, _ := config.Lookup("view.active")
	return config.Set(text, "view.active", s.TOML(name))
}

// writeScope writes a settings file a view command changed: config.toml,
// or the session's own file.
func writeScope(path, text string) error {
	return writeSettingsFile(path, text)
}

// loadView makes a view the one in effect, everywhere or for one session,
// taking out the unsaved changes on the view before it: asked first when
// view.unsaved_changes is ask, and listed when lost, so they can be put
// back.
func loadView(e env, out, errOut io.Writer, name, session string, discard bool) error {
	if !viewExists(e, name) {
		_, _ = fmt.Fprintf(errOut, "No view is called %s\n\nSee every view with:\n  luma-hud view list\n", name)
		return exitError(exitCouldNt)
	}
	r := config.ResolveFor(e.getenv, session)
	path, text, shown, err := scopeTarget(e, errOut, session)
	if err != nil {
		return err
	}
	if len(r.View.Unsaved) > 0 && r.Settings.AskUnsaved && !discard {
		_, _ = fmt.Fprintf(errOut, "%s has unsaved changes: %s\n\nSave them first with:\n  luma-hud view save\nor load anyway, losing them, with:\n  luma-hud view load %s --discard\n",
			r.View.Name, strings.Join(r.View.Unsaved, ", "), name)
		return exitError(exitRefused)
	}
	text, taken, err := withoutViewKeys(text)
	if err == nil {
		text, err = setActive(text, name)
	}
	if err != nil {
		return refuseEdit(errOut, shown, "view.active", err)
	}
	if err := writeScope(path, text); err != nil {
		return err
	}
	kind := ""
	if strings.HasPrefix(name, config.PresetPrefix) || !slices.Contains(ownViews(e), name) {
		kind = " (preset)"
	}
	_, _ = fmt.Fprintf(out, "Loaded %s%s\n  %s\n", strings.TrimPrefix(name, config.PresetPrefix), kind, shown)
	writeLost(out, r.View.Name, taken)
	return nil
}

// writeLost lists the unsaved changes a view command took out, so they
// can be put back with luma-hud set.
func writeLost(out io.Writer, from string, taken map[string]string) {
	if len(taken) == 0 {
		return
	}
	keys := make([]string, 0, len(taken))
	for k := range taken {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	_, _ = fmt.Fprintf(out, "  unsaved changes on %s, not kept:\n", from)
	for _, k := range keys {
		_, _ = fmt.Fprintf(out, "    %s = %s\n", k, shown(taken[k]))
	}
}

// saveView writes every view key as in effect into views/<name>.toml, with
// the version that wrote it, then takes them out of the settings file they
// came from and makes the view the one in effect. Saving over another view
// of the person's, or taking a preset's place, needs --overwrite, which the
// agent passes once the person has said so.
func saveView(e env, out, errOut io.Writer, name, session string, overwrite bool) error {
	r := config.ResolveFor(e.getenv, session)
	if name == "" {
		name = r.View.Name
		if r.View.Preset {
			_, _ = fmt.Fprintf(errOut, "%s is a preset: give your view a name, or take its place\n  luma-hud view save <name>\n  luma-hud view save %s --overwrite\n",
				strings.TrimPrefix(name, config.PresetPrefix), strings.TrimPrefix(name, config.PresetPrefix))
			return exitError(exitRefused)
		}
	}
	if !config.ValidViewName(name) {
		_, _ = fmt.Fprintf(errOut, "%q cannot be a view's name\n  lowercase letters, digits, - and _, starting with a letter, at most 32\n", name)
		return exitError(exitCouldNt)
	}
	own := slices.Contains(ownViews(e), name)
	_, isPreset := config.PresetNamed(name)
	switch {
	case own && name != r.View.Name && !overwrite:
		_, _ = fmt.Fprintf(errOut, "You have a view called %s already\n  save over it with: luma-hud view save %s --overwrite\n", name, name)
		return exitError(exitRefused)
	case !own && isPreset && !overwrite:
		_, _ = fmt.Fprintf(errOut, "%s is a preset\n  take its place with your own %s: luma-hud view save %s --overwrite\n  the preset stays as preset:%s\n", name, name, name, name)
		return exitError(exitRefused)
	}
	file, err := config.ViewFile(e.getenv, name)
	if err != nil {
		return err
	}
	view := "[luma-hud]\nversion = \"" + version() + "\"\n"
	keys := make([]string, 0, len(r.Values))
	for k := range r.Values {
		if config.IsViewKey(k) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		s, _, _ := config.Lookup(k)
		if view, err = config.Set(view, k, s.TOML(r.Values[k].Written)); err != nil {
			return fmt.Errorf("writing %s: %w", k, err)
		}
	}
	if err := writeSettingsFile(file, view); err != nil {
		return err
	}
	path, text, shown, err := scopeTarget(e, errOut, session)
	if err != nil {
		return err
	}
	text, _, err = withoutViewKeys(text)
	if err == nil {
		text, err = setActive(text, name)
	}
	if err != nil {
		return refuseEdit(errOut, shown, "view.active", err)
	}
	if err := writeScope(path, text); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "Saved %s\n  %s\n  in effect, %s\n", name, tilde(e, file), shown)
	if isPreset && !own {
		_, _ = fmt.Fprintf(out, "  it takes the place of the preset, which stays as preset:%s\n", name)
	}
	return nil
}

// deleteView removes a person's view, and clears view.active wherever it
// named it, config.toml and each session's own file, so each falls back to
// what it would have without it (docs/design/views/plan.md, choice 3).
func deleteView(e env, out, errOut io.Writer, name string) error {
	_, isPreset := config.PresetNamed(name)
	switch {
	case strings.HasPrefix(name, config.PresetPrefix), isPreset && !slices.Contains(ownViews(e), name):
		_, _ = fmt.Fprintf(errOut, "%s is a preset: it can't be deleted\n", strings.TrimPrefix(name, config.PresetPrefix))
		return exitError(exitRefused)
	case !slices.Contains(ownViews(e), name):
		_, _ = fmt.Fprintf(errOut, "You have no view called %s\n\nSee every view with:\n  luma-hud view list\n", name)
		return exitError(exitCouldNt)
	}
	file, err := config.ViewFile(e.getenv, name)
	if err != nil {
		return err
	}
	if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	cleared := []string{}
	if path, err := config.File(e.getenv); err == nil {
		if clearActive(path, name) {
			cleared = append(cleared, tilde(e, path))
		}
	}
	if dir, err := config.StateDir(e.getenv); err == nil {
		for _, f := range sessionFiles(filepath.Join(dir, "sessions", config.Harness), ".toml") {
			if clearActive(f, name) {
				cleared = append(cleared, "session "+shortID(strings.TrimSuffix(filepath.Base(f), ".toml")))
			}
		}
	}
	now := config.Resolve(e.getenv).View
	_, _ = fmt.Fprintf(out, "Deleted %s\n", name)
	if len(cleared) > 0 {
		kind := ""
		if now.Preset {
			kind = " (preset)"
		}
		_, _ = fmt.Fprintf(out, "  it was in effect in %s; now %s%s\n", strings.Join(cleared, ", "), strings.TrimPrefix(now.Name, config.PresetPrefix), kind)
	}
	return nil
}

// clearActive takes view.active out of a settings file when it names the
// view; true when it did. Best effort: a file it cannot change is left.
func clearActive(path, name string) bool {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return false
	}
	written, _ := config.Parse(string(data))
	if written["view.active"] != name {
		return false
	}
	after, was, err := config.Unset(string(data), "view.active")
	if err != nil || !was {
		return false
	}
	// A session's own file keeps its time, so it still applies, or not, as
	// before; writing it would make it newer than config.toml.
	info, statErr := os.Stat(path)
	if err := writeSettingsFile(path, after); err != nil {
		return false
	}
	if statErr == nil {
		_ = os.Chtimes(path, info.ModTime(), info.ModTime())
	}
	return true
}
