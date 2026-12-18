package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// groupDebug is the help heading for debugging.
const groupDebug = "DEBUGGING"

// debugDefault is how long debug mode lasts unless told otherwise: long enough
// to reproduce a bug, short enough that forgetting it costs little. A setting
// from v0.3.
const debugDefault = time.Hour

// newDebugCommand is hud debug: on, off and status, kept as state only, never
// a flag on render (docs/design/research-cli.md, Debugging).
func newDebugCommand(e env) *cobra.Command {
	c := &cobra.Command{
		Use:         "debug",
		Short:       "Log every update Claude Code sends, to find a bug",
		Annotations: map[string]string{"group": groupDebug, "order": "on off status"},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	var forLength string
	var untilOff bool
	on := &cobra.Command{
		Use:   "on",
		Short: "Log every update, for an hour unless told otherwise",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return debugOn(e, c.OutOrStdout(), forLength, untilOff)
		},
	}
	on.Flags().StringVar(&forLength, "for", "", "How long, such as 30m, 3h or 2d")
	on.Flags().BoolVar(&untilOff, "until-off", false, "Keep logging until debug off")
	off := &cobra.Command{
		Use:   "off",
		Short: "Stop logging, keeping what was logged",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return debugOff(e, c.OutOrStdout())
		},
	}
	status := &cobra.Command{
		Use:   "status",
		Short: "Whether debugging is on, and the last few updates",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return debugStatus(e, c.OutOrStdout())
		},
	}
	c.AddCommand(on, off, status)
	return c
}

func debugOn(e env, w io.Writer, forLength string, untilOff bool) error {
	if forLength != "" && untilOff {
		return errors.New("use --for or --until-off, not both")
	}
	length := debugDefault
	if forLength != "" {
		var err error
		if length, err = parseLength(forLength); err != nil {
			return err
		}
	}
	s, file, err := readState(e)
	if err != nil {
		return err
	}
	now := e.now()
	s.Debug = debugState{UntilOff: untilOff}
	if !untilOff {
		s.Debug.Until = now.Add(length).UTC()
	}
	if err := writeState(file, s); err != nil {
		return err
	}
	dir, err := logDir(e)
	if err != nil {
		return err
	}
	if untilOff {
		_, _ = fmt.Fprintf(w, "Debugging is on, until you turn it off\n  logging to %s/\n\nTurn it off with:\n  luma-hud debug off\n", tilde(e, dir))
		return nil
	}
	_, _ = fmt.Fprintf(w, "Debugging is on, until %s\n  logging to %s/\n", clock(s.Debug.Until, now), tilde(e, dir))
	return nil
}

func debugOff(e env, w io.Writer) error {
	s, file, err := readState(e)
	if err != nil {
		return err
	}
	now := e.now()
	if s.Debug.on(now) {
		s.Debug = debugState{Until: now.UTC()}
		if err := writeState(file, s); err != nil {
			return err
		}
	}
	dir, err := logDir(e)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "Debugging is off\n  the log is in %s/\n", tilde(e, dir))
	return nil
}

func debugStatus(e env, w io.Writer) error {
	s, _, err := readState(e)
	if err != nil {
		return err
	}
	dir, err := logDir(e)
	if err != nil {
		return err
	}
	now := e.now()
	switch {
	case s.Debug.UntilOff:
		_, _ = fmt.Fprintf(w, "Debugging is on, until you turn it off\n  logging to %s/\n", tilde(e, dir))
	case s.Debug.on(now):
		_, _ = fmt.Fprintf(w, "Debugging is on, until %s\n  logging to %s/\n", clock(s.Debug.Until, now), tilde(e, dir))
	default:
		heading := "Debugging is off"
		if !s.Debug.Until.IsZero() {
			heading += ", since " + clock(s.Debug.Until, now)
		}
		_, _ = fmt.Fprintln(w, heading)
		if _, err := os.Stat(dir); err == nil {
			_, _ = fmt.Fprintf(w, "  the log is in %s/\n", tilde(e, dir))
		}
		_, _ = fmt.Fprint(w, "\nTurn it on with:\n  luma-hud debug on\n")
		return nil
	}
	lines := recentUpdates(dir, 3)
	if len(lines) == 0 {
		_, _ = fmt.Fprintln(w, "  no updates logged yet")
		return nil
	}
	_, _ = fmt.Fprintln(w)
	color := e.isTerminal != nil && e.isTerminal()
	for _, l := range lines {
		composite := l.Composite
		if !color {
			composite = escapes.ReplaceAllString(composite, "")
		}
		_, _ = fmt.Fprintf(w, "  %s  %s\n            %s\n", l.Time.In(now.Location()).Format("15:04:05"), composite, facts(l.Normalized))
	}
	return nil
}

// escapes matches the color codes in a composite.
var escapes = regexp.MustCompile("\x1b\\[[0-9;]*m")

// facts is what decided a logged update, in a few words.
func facts(n normalizedFacts) string {
	windows := "none"
	if n.UsageWindows {
		windows = "yes"
	}
	context := "unknown"
	if n.ContextKnown {
		context = fmt.Sprintf("known, %d tokens", n.ContextTokens)
	}
	cost := "none"
	if n.CostUSD != nil {
		cost = fmt.Sprintf("$%.2f", *n.CostUSD)
	}
	return fmt.Sprintf("usage windows: %s, context: %s, cost: %s", windows, context, cost)
}

// recentUpdates reads the last n updates from the most recently written log
// file.
func recentUpdates(dir string, n int) []debugLine {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var newest fs.FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		if newest == nil || info.ModTime().After(newest.ModTime()) {
			newest = info
		}
	}
	if newest == nil {
		return nil
	}
	f, err := os.Open(filepath.Clean(filepath.Join(dir, newest.Name())))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	// The last 256 KB hold the last few updates; a line cut at the start of
	// that window is skipped.
	if size := newest.Size(); size > 256<<10 {
		if _, err := f.Seek(size-256<<10, io.SeekStart); err != nil {
			return nil
		}
	}
	var lines []debugLine
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 0, 64<<10), 4<<20)
	for scan.Scan() {
		var l debugLine
		if json.Unmarshal(scan.Bytes(), &l) == nil && l.Msg == "update" {
			lines = append(lines, l)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

// parseLength reads a length such as 30m, 3h or 2d.
func parseLength(s string) (time.Duration, error) {
	var d time.Duration
	var err error
	if days, ok := strings.CutSuffix(s, "d"); ok {
		var n float64
		n, err = strconv.ParseFloat(days, 64)
		d = time.Duration(n * float64(24*time.Hour))
	} else {
		d, err = time.ParseDuration(s)
	}
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("--for %s: give a length such as 30m, 3h or 2d", s)
	}
	return d, nil
}

// clock shows a time as the hour and minute when it is today, with the day
// when not, in now's time zone.
func clock(t, now time.Time) string {
	t = t.In(now.Location())
	if t.YearDay() == now.YearDay() && t.Year() == now.Year() {
		return t.Format("15:04")
	}
	return t.Format("Jan 2 15:04")
}
