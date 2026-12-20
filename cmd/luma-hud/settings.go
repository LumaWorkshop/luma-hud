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
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// groupSettings is the help heading for seeing and changing the line.
const groupSettings = "YOUR STATUS LINE"

// newSettingsCommand is luma-hud settings: every setting, its value and
// where it came from (docs/design/research-settings.md, S9).
func newSettingsCommand(e env) *cobra.Command {
	var session, filter string
	c := &cobra.Command{
		Use:         "settings",
		Short:       "Show every setting and where its value came from",
		Long:        settingsReference(),
		Annotations: map[string]string{"group": groupSettings},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			only, err := facetFilter(c.ErrOrStderr(), filter)
			if err != nil {
				return err
			}
			sweepSessions(e)
			return showSettings(e, c.OutOrStdout(), c.ErrOrStderr(), session, only)
		},
	}
	c.Flags().StringVar(&session, "session", "", "Show one session's settings, its own changes marked this session")
	c.Flags().StringVar(&filter, "filter", "", "Only some facets' settings, such as facet=git,usage")
	return c
}

// newSetCommand is luma-hud set: one verb for any setting, by its key in the
// file (S5, S6).
func newSetCommand(e env) *cobra.Command {
	var session string
	c := &cobra.Command{
		Use:   "set <key> <value>...",
		Short: "Change a setting, in your config.toml",
		Long: "Change a setting, in your config.toml. A list takes its words apart,\n" +
			"such as luma-hud set usage.five_hour.color_when warn critical; none for\n" +
			"an empty list. luma-hud unset returns any setting to its default.\n\n" +
			"With --session, the change is for that session only. Its own changes are\n" +
			"used until config.toml changes, then set aside.",
		Annotations: map[string]string{"group": groupSettings},
		Args:        cobra.MinimumNArgs(2),
		RunE: func(c *cobra.Command, args []string) error {
			sweepSessions(e)
			return setSetting(e, c.ErrOrStderr(), args[0], args[1:], session)
		},
	}
	c.Flags().StringVar(&session, "session", "", "Change it for one session only, by its id")
	return c
}

// newUnsetCommand is luma-hud unset: a setting back to its default.
func newUnsetCommand(e env) *cobra.Command {
	var session string
	c := &cobra.Command{
		Use:         "unset <key>",
		Short:       "Put a setting back to its default",
		Long:        "Put a setting back to its default. With --session, remove that session's\nown change, so it follows config.toml again.",
		Annotations: map[string]string{"group": groupSettings},
		Args:        cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			sweepSessions(e)
			return unsetSetting(e, c.ErrOrStderr(), args[0], session)
		},
	}
	c.Flags().StringVar(&session, "session", "", "Remove one session's own change, by its id")
	return c
}

// settingsReference is every setting and what it is for, from the settings
// table: the help for luma-hud settings.
func settingsReference() string {
	var b strings.Builder
	b.WriteString("SETTINGS\n")
	width := 0
	for _, s := range config.Table() {
		width = max(width, len(s.Key))
	}
	for _, s := range config.Table() {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, s.Key, s.Description)
	}
	b.WriteString("\nFor one model, put models.<name>. in front of " +
		"effort_expensive_from,\nsuch as models.claude-sonnet.effort_expensive_from.\n")
	return b.String()
}

// showSettings lists every effective setting, defaults dim on a terminal so
// what was changed stands out. Problems in the file go to standard error.
func showSettings(e env, out, errOut io.Writer, session string, only []string) error {
	if session != "" && !config.ValidSessionID(session) {
		_, _ = fmt.Fprintf(errOut, "%q is not a session id\n", session)
		return exitError(exitCouldNt)
	}
	r := config.ResolveFor(e.getenv, session)
	keys := make([]string, 0, len(r.Values))
	for _, s := range config.Table() {
		keys = append(keys, s.Key)
	}
	var models []string
	for k := range r.Values {
		if strings.HasPrefix(k, "models.") {
			models = append(models, k)
		}
	}
	sort.Strings(models)
	keys = append(keys, models...)
	if only != nil {
		keys = slices.DeleteFunc(keys, func(k string) bool { return !slices.Contains(only, facetOfKey(k)) })
	}

	color := colorOut(e)
	keyWidth, valueWidth := len("SETTING"), len("VALUE")
	for _, k := range keys {
		keyWidth = max(keyWidth, len(k))
		valueWidth = max(valueWidth, columns(shown(r.Values[k].Written)))
	}
	_, _ = fmt.Fprintf(out, "%-*s  %-*s  %s\n", keyWidth, "SETTING", valueWidth, "VALUE", "FROM")
	for _, k := range keys {
		v := r.Values[k]
		value := shown(v.Written)
		row := fmt.Sprintf("%-*s  %s%s  %s", keyWidth, k, value, strings.Repeat(" ", valueWidth-columns(value)), v.From)
		if color && v.From == config.FromDefault {
			row = "\x1b[2m" + row + "\x1b[0m"
		}
		_, _ = fmt.Fprintln(out, row)
	}
	for _, p := range r.Problems {
		then := "using the default"
		if p.Unknown {
			then = "ignored"
		}
		_, _ = fmt.Fprintf(errOut, "luma-hud: config.toml: %s; %s\n", p, then)
	}
	if r.Path != "" {
		_, _ = fmt.Fprintf(errOut, "\nYour settings are in %s\n", tilde(e, r.Path))
	}
	if r.SessionUsed {
		_, _ = fmt.Fprintf(errOut, "This session's own are in %s\n", tilde(e, r.SessionPath))
	}
	return nil
}

// facetOfKey is the facet a setting is about: its first part, or for a
// segment group's setting, its segments' facet; empty for Luma HUD's own.
func facetOfKey(key string) string {
	if rest, ok := strings.CutPrefix(key, "group."); ok {
		name, _, _ := strings.Cut(rest, ".")
		for _, g := range segment.Groups(segment.Settings{}) {
			if g.Name == "group."+name && len(g.Segments) > 0 {
				return g.Segments[0].Facet()
			}
		}
		return ""
	}
	facet, _, _ := strings.Cut(key, ".")
	if slices.Contains(facets(), facet) {
		return facet
	}
	return ""
}

// shown is a value as luma-hud settings prints it: quoted when spaces at its
// ends would otherwise vanish.
func shown(v string) string {
	if v == "" || strings.TrimSpace(v) != v {
		return strconv.Quote(v)
	}
	return v
}

// columns is how wide text is in the terminal, one column a character.
func columns(s string) int { return len([]rune(s)) }

// setSetting checks a value and writes it into config.toml, changing only
// that key's line.
func setSetting(e env, w io.Writer, key string, values []string, session string) error {
	value := strings.Join(values, " ")
	s, model, err := config.Lookup(key)
	if err != nil {
		return refuseUnknown(w, key, "luma-hud set "+config.Nearest(key)+" "+value)
	}
	if session != "" && s.EverywhereOnly {
		_, _ = fmt.Fprintf(w, "%s is about Luma HUD itself, not one session's line\n  set it for every session: luma-hud set %s %s\n", key, key, value)
		return exitError(exitCouldNt)
	}
	if len(values) > 1 && s.Kind != config.KindList {
		_, _ = fmt.Fprintf(w, "%s takes one value\n  quote it if it has spaces: luma-hud set %s %q\n", key, key, value)
		return exitError(exitCouldNt)
	}
	written, err := s.Parse(value)
	if err != nil {
		_, _ = fmt.Fprintf(w, "%s cannot be %s\n  %s\n", key, value, err)
		return exitError(exitCouldNt)
	}
	path, text, from, err := changeTarget(e, w, session)
	if err != nil {
		return err
	}
	if err := refuseBroken(w, e, path, text); err != nil {
		return err
	}
	before := config.ResolveFor(e.getenv, session)
	was := describe(before, key, model)
	shownPath := where(e, path, session)
	if v, ok := before.Values[key]; ok && v.From == from && v.Written == written {
		_, _ = fmt.Fprintf(w, "set  %s = %s\n  %s\n  already %s\n", key, written, shownPath, written)
		return nil
	}
	after, err := config.Set(text, key, s.TOML(written))
	if err == nil {
		err = config.Verify(text, after, key, written)
	}
	if err != nil {
		return refuseEdit(w, shownPath, key, err)
	}
	if err := writeSettingsFile(path, after); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "set  %s = %s\n  %s\n  was %s\n", key, written, shownPath, was)
	return nil
}

// unsetSetting removes a setting's line from config.toml, so it takes its
// default again.
func unsetSetting(e env, w io.Writer, key, session string) error {
	_, model, err := config.Lookup(key)
	if err != nil {
		return refuseUnknown(w, key, "luma-hud unset "+config.Nearest(key))
	}
	path, text, _, err := changeTarget(e, w, session)
	if err != nil {
		return err
	}
	if err := refuseBroken(w, e, path, text); err != nil {
		return err
	}
	shownPath := where(e, path, session)
	after, was, err := config.Unset(text, key)
	if err == nil && was {
		err = config.Verify(text, after, key, "")
	}
	if err != nil {
		return refuseEdit(w, shownPath, key, err)
	}
	if was {
		if err := writeSettingsFile(path, after); err != nil {
			return err
		}
	}
	now := describe(config.ResolveFor(e.getenv, session), key, model)
	if !was {
		_, _ = fmt.Fprintf(w, "unset  %s\n  %s\n  not set there; %s\n", key, shownPath, now)
		return nil
	}
	_, _ = fmt.Fprintf(w, "unset  %s\n  %s\n  now %s\n", key, shownPath, now)
	return nil
}

// changeTarget is the file a change goes to, its text, and the source its
// values show as: config.toml, or with a session, the session's own file.
func changeTarget(e env, w io.Writer, session string) (path, text string, from config.Source, err error) {
	if session == "" {
		path, text, err = readSettingsFile(e)
		return path, text, config.FromFile, err
	}
	path, text, err = sessionTarget(e, w, session)
	return path, text, config.FromSession, err
}

// where says where a change went, as set and unset print it.
func where(e env, path, session string) string {
	if session == "" {
		return tilde(e, path)
	}
	return "this session only, " + tilde(e, path)
}

// describe says a setting's effective value, and that it is the default when
// it is: "50, the default".
func describe(r config.Resolved, key, model string) string {
	if model != "" {
		if v, ok := r.Values[key]; ok {
			return v.Written
		}
		s, _, _ := config.Lookup(key)
		if v, ok := config.FromTable(s.Key, model); ok {
			return v + ", from the model table"
		}
		return r.Values[s.Key].Written + ", the default"
	}
	v := r.Values[key]
	if v.From == config.FromDefault {
		return shown(v.Written) + ", the default"
	}
	return shown(v.Written)
}

// refuseUnknown is the refusal for a key that names no setting, with the
// nearest key when one is close.
func refuseUnknown(w io.Writer, key, corrected string) error {
	_, _ = fmt.Fprintf(w, "No setting is called %s\n", key)
	if near := config.Nearest(key); near != "" {
		_, _ = fmt.Fprintf(w, "\nDid you mean:\n  %s\n", corrected)
	}
	_, _ = fmt.Fprintf(w, "\nSee every setting with:\n  luma-hud settings\n")
	return exitError(exitCouldNt)
}

// refuseBroken refuses to edit a settings file that does not parse: the
// person fixes it first, since the same command would fail again.
func refuseBroken(w io.Writer, e env, path, text string) error {
	_, problems := config.Parse(text)
	for _, p := range problems {
		if p.Key == "" {
			_, _ = fmt.Fprintf(w, "%s has a mistake\n  %s\n\nFix it, then run this again.\n", tilde(e, path), p)
			return exitError(exitRefused)
		}
	}
	return nil
}

// refuseEdit is the refusal for a key set can only leave to a person.
func refuseEdit(w io.Writer, path, key string, err error) error {
	var edit *config.EditError
	if errors.As(err, &edit) {
		_, _ = fmt.Fprintf(w, "%s cannot be changed safely in %s\n  line %d: %s\n\nChange that line by hand.\n", key, path, edit.Line, edit.Msg)
		return exitError(exitRefused)
	}
	_, _ = fmt.Fprintf(w, "%s cannot be changed safely in %s\n  %s\n\nChange it by hand.\n", key, path, err)
	return exitError(exitRefused)
}

// readSettingsFile reads config.toml; a file not there yet reads as empty.
func readSettingsFile(e env) (string, string, error) {
	path, err := config.File(e.getenv)
	if err != nil {
		return "", "", err
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return path, "", nil
	}
	if err != nil {
		return "", "", fmt.Errorf("reading %s: %w", path, err)
	}
	return path, string(data), nil
}

// writeSettingsFile writes config.toml whole to a temporary file, then
// renames it, so a failure never leaves it half written.
func writeSettingsFile(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.toml")
	if err != nil {
		return err
	}
	if _, err := tmp.WriteString(text); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
