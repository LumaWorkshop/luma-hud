package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/harness/claudecode"
	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// printFlags are what print takes: which update to draw, and what to layer
// on it. explain takes the same first four (ADR-0021).
type printFlags struct {
	session string
	from    string
	frozen  bool
	columns int
	with    []string
	without []string
	given   []string
	labels  bool
	force   bool
}

// newPrintCommand is luma-hud print: the composite drawn here, once, as
// render would draw it now, changing nothing (ADR-0021; R45).
func newPrintCommand(e env) *cobra.Command {
	var f printFlags
	c := &cobra.Command{
		Use:   "print",
		Short: "Draw your status line here, changing nothing",
		Long: "Draw the status line here, once, as render would draw it now: from the\n" +
			"latest update of any session, or the session named. Git and the clock are\n" +
			"read again, so it is current; --frozen draws exactly what render drew.\n" +
			"--with and --without show what a change would do, saving nothing.",
		Annotations: map[string]string{"group": groupSettings},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			sweepSessions(e)
			return printLine(e, c.OutOrStdout(), c.ErrOrStderr(), f)
		},
	}
	addUpdateFlags(c, &f)
	c.Flags().IntVar(&f.columns, "columns", 0, "Draw at this width, not the update's")
	c.Flags().StringArrayVar(&f.with, "with", nil, "Draw as if key=value were set; repeat for more")
	c.Flags().StringArrayVar(&f.without, "without", nil, "Draw as if key were back to its default; repeat for more")
	c.Flags().BoolVar(&f.labels, "labels", false, "Name each item under the line: its anatomy")
	c.Flags().BoolVar(&f.force, "force-color", false, "Color the line even when the output is not a terminal, as when typed with ! in Claude Code")
	return c
}

// addUpdateFlags are the flags that say which update to draw, shared by
// print and explain.
func addUpdateFlags(c *cobra.Command, f *printFlags) {
	c.Flags().StringVar(&f.session, "session", "", "Draw this session's latest update, by its id")
	c.Flags().Bool("last", false, "Draw the latest update from any session (the default)")
	c.Flags().StringVar(&f.from, "from", "", "Draw from a saved last-update file, such as a test fixture")
	c.Flags().BoolVar(&f.frozen, "frozen", false, "Draw exactly what render drew, reading nothing again")
	c.Flags().StringArrayVar(&f.given, "given", nil, "Draw as if a segment's value were this, segment=value; repeat for more")
}

// drawn is an update drawn as print draws it.
type drawn struct {
	lines    []render.DrawnLine
	session  string
	columns  int
	groups   []segment.Group
	resolved config.Resolved
	in       segment.Input
}

// printLine draws the update f names and says which session it was.
func printLine(e env, out, errOut io.Writer, f printFlags) error {
	d, err := drawUpdate(e, errOut, f, colorOut(e) || f.force)
	if err != nil {
		return err
	}
	if f.labels {
		_, _ = fmt.Fprint(out, anatomy(d))
	} else {
		for _, l := range d.lines {
			_, _ = fmt.Fprintln(out, l.Text)
		}
	}
	lines := "1 line"
	if len(d.lines) != 1 {
		lines = fmt.Sprintf("%d lines", len(d.lines))
	}
	session := "session " + shortID(d.session)
	if d.session == "" {
		session = "no session id"
	}
	_, _ = fmt.Fprintf(errOut, "\n%s, %s at %d columns\n", session, lines, d.columns)
	return nil
}

// drawUpdate loads the update f names and draws it with the session's
// settings, any --with layered on.
func drawUpdate(e env, w io.Writer, f printFlags, color bool) (drawn, error) {
	u, err := loadUpdate(e, w, f)
	if err != nil {
		return drawn{}, err
	}
	snap, err := claudecode.Parse(bytes.NewReader(u.Input))
	if err != nil {
		_, _ = fmt.Fprintf(w, "The update cannot be read\n  %s\n", err)
		return drawn{}, exitError(exitCouldNt)
	}
	with, err := keyValues(f.with)
	var resolved config.Resolved
	if err == nil {
		resolved, err = config.ResolveWith(e.getenv, snap.SessionID, with, f.without)
	}
	if err != nil {
		_, _ = fmt.Fprintf(w, "%s\n\nSee every setting with:\n  luma-hud settings\n", err)
		return drawn{}, exitError(exitCouldNt)
	}
	settings := resolved.Settings
	groups := segment.Groups(settings.Segments)
	src := sourcesFor(e, u, f.frozen, settings.Deadline)
	given, err := parseGivens(f.given)
	if err == nil {
		err = given.apply(&snap, &src)
	}
	if err != nil {
		_, _ = fmt.Fprintln(w, err)
		return drawn{}, exitError(exitCouldNt)
	}
	values := collect.Gather(needs(groups, settings.Choices), src, snap)
	columns := u.Columns
	if f.columns > 0 {
		columns = f.columns
	}
	in := segment.Input{Snapshot: snap, Values: values, View: viewOf(resolved.View)}
	lines, _ := render.ComposeLines(groups, settings.Choices, in, render.Options{
		Separator:        settings.Separator,
		Color:            color && settings.Scheme != "none",
		Columns:          columns,
		PreferredLineMax: settings.PreferredLineMax,
	})
	return drawn{lines: lines, session: snap.SessionID, columns: columns, groups: groups, resolved: resolved, in: in}, nil
}

// sourcesFor reads Git and the clock again, as render would now; frozen,
// it hands back what render read.
func sourcesFor(e env, u lastUpdate, frozen bool, deadline time.Duration) collect.Sources {
	src := collect.Sources{
		Clock:             e.now,
		Git:               collect.ReadGit,
		Deadline:          deadline,
		AutoCompactWindow: u.AutoCompactWindow,
	}
	if frozen {
		src.Clock = func() time.Time { return u.Now }
		src.Git = func(context.Context, string) collect.Git {
			if u.Git == nil {
				return collect.Git{}
			}
			return *u.Git
		}
	}
	return src
}

// loadUpdate reads the last update f names: a file, a session's, or the
// latest of any session's.
func loadUpdate(e env, w io.Writer, f printFlags) (lastUpdate, error) {
	file := f.from
	switch {
	case file != "":
	case f.session != "":
		path, ok := lastUpdateFile(e, f.session)
		if !ok {
			_, _ = fmt.Fprintf(w, "%q is not a session id\n", f.session)
			return lastUpdate{}, exitError(exitCouldNt)
		}
		file = path
	default:
		file = latestUpdate(e)
	}
	data, err := os.ReadFile(filepath.Clean(file))
	if file == "" || errors.Is(err, fs.ErrNotExist) {
		if f.session != "" {
			_, _ = fmt.Fprintf(w, "No update from session %s yet\n  Luma HUD keeps one once it draws that session's status line.\n", shortID(f.session))
		} else {
			_, _ = fmt.Fprint(w, "No status line drawn yet\n  Luma HUD keeps each session's latest update once Claude Code runs it.\n  Check the setup with: luma-hud doctor\n")
		}
		return lastUpdate{}, exitError(exitCouldNt)
	}
	if err != nil {
		return lastUpdate{}, fmt.Errorf("reading %s: %w", file, err)
	}
	var u lastUpdate
	if err := json.Unmarshal(data, &u); err != nil {
		_, _ = fmt.Fprintf(w, "%s is not a last update\n  %s\n", file, err)
		return lastUpdate{}, exitError(exitCouldNt)
	}
	return u, nil
}

// latestUpdate is the newest session's last update; empty for none.
func latestUpdate(e env) string {
	dir, err := config.CacheDir(e.getenv)
	if err != nil {
		return ""
	}
	var newest string
	var at time.Time
	for _, f := range sessionFiles(filepath.Join(dir, "sessions", config.Harness), ".json") {
		if info, err := os.Stat(f); err == nil && info.ModTime().After(at) {
			newest, at = f, info.ModTime()
		}
	}
	return newest
}

// keyValues splits --with's key=value pairs.
func keyValues(pairs []string) (map[string]string, error) {
	m := map[string]string{}
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			return nil, fmt.Errorf("--with takes key=value, such as --with context.percent.show=always; got %s", p)
		}
		m[k] = v
	}
	return m, nil
}

// shortID is a session id cut to its first part, as people read it.
func shortID(id string) string {
	if first, _, ok := strings.Cut(id, "-"); ok && len(first) >= 6 {
		return first
	}
	return id
}
