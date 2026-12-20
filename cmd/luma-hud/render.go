package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/harness/claudecode"
	"github.com/lumaworkshop/luma-hud/internal/render"
	"github.com/lumaworkshop/luma-hud/internal/segment"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// newRenderCommand is what the harness runs on every update.
func newRenderCommand(e env) *cobra.Command {
	return &cobra.Command{
		Use:         "render",
		Short:       "Print the status line from the harness snapshot on stdin",
		Annotations: map[string]string{"group": groupHarness},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			line := renderLine(e)
			_, _ = fmt.Fprintln(c.OutOrStdout(), line)
			return nil
		},
	}
}

// renderLine reads the harness snapshot and draws the composite. It never
// fails: when nothing can be shown, or anything panics, it returns the
// fallback line, and the reason is written for luma-hud doctor (R9).
func renderLine(e env) (line string) {
	defer func() {
		if r := recover(); r != nil {
			recordFailure(e, fmt.Errorf("render failed: %v", r))
			line = render.Fallback(e.getenv("NO_COLOR") == "")
		}
	}()
	return drawLine(e)
}

// drawLine is renderLine's work, which renderLine guards.
func drawLine(e env) string {
	raw, readErr := io.ReadAll(e.stdin)
	snap, err := claudecode.Parse(bytes.NewReader(raw))
	// The session's own changes are layered on when its file is the newer
	// (agent-interface/plan.md, choice 2); with no session, config.toml.
	resolved := config.ResolveFor(e.getenv, snap.SessionID)
	settings := resolved.Settings
	color := e.getenv("NO_COLOR") == "" && e.getenv("TERM") != "dumb" && settings.Scheme != "none"
	if err := settingsFailure(resolved); err != nil {
		recordFailure(e, err)
	}
	if readErr != nil {
		recordFailure(e, readErr)
		return render.Fallback(color)
	}
	debugOn := debugIsOn(e)
	if err != nil {
		recordFailure(e, err)
		line := render.Fallback(color)
		if debugOn {
			logUpdate(e, raw, snap, line, map[string]string{"all": "failed: " + err.Error()}, settings.LogMaxSize)
		}
		return line
	}

	groups := segment.Groups(settings.Segments)
	window, columns := autoCompactWindow(e.getenv), columnsFrom(e.getenv)
	values := collect.Gather(needs(groups, settings.Choices), collect.Sources{
		Clock:             e.now,
		Git:               collect.ReadGit,
		Deadline:          settings.Deadline,
		AutoCompactWindow: window,
	}, snap)
	update := lastUpdate{Input: raw, Columns: columns, AutoCompactWindow: window, Now: values.Now}
	if values.Git.Known {
		update.Git = &values.Git
	}
	keepLastUpdate(e, snap.SessionID, update)

	in := segment.Input{Snapshot: snap, Values: values, View: viewOf(resolved.View)}
	lines, failures := compose(groups, settings, in, columns, color)
	if len(failures) > 0 {
		recordFailure(e, errors.Join(failures...))
	}
	line := strings.Join(lines, "\n")
	if line == "" {
		recordFailure(e, errNothingShown)
		line = render.Fallback(color)
	}
	if debugOn {
		logUpdate(e, raw, snap, line, render.Explain(groups, settings.Choices, in), settings.LogMaxSize)
	}
	return line
}

// viewOf is the view in effect, as the meta facet shows it.
func viewOf(v config.View) segment.View {
	return segment.View{Name: v.Name, Session: v.Session, Unsaved: len(v.Unsaved) > 0}
}

// compose draws the composite for one update: what render and print share,
// so print can never draw differently (ADR-0021).
func compose(groups []segment.Group, settings config.Settings, in segment.Input, columns int, color bool) ([]string, []error) {
	return render.Compose(groups, settings.Choices, in, render.Options{
		Separator:        settings.Separator,
		Color:            color,
		Columns:          columns,
		PreferredLineMax: settings.PreferredLineMax,
	})
}

// errNothingShown means every segment hid or failed.
var errNothingShown = errors.New("no segment had anything to show")

// needs are the collected values the segments that can show read: none for
// a segment set to never or whose facet is off, so Git off runs no Git.
func needs(groups []segment.Group, c config.Choices) []collect.Kind {
	var kinds []collect.Kind
	for _, g := range groups {
		for _, s := range g.Segments {
			if !s.Required && (c.Disabled[s.Facet()] || c.Segments[s.Name].Show == segment.Never) {
				continue
			}
			for _, k := range s.Needs {
				if !slices.Contains(kinds, k) {
					kinds = append(kinds, k)
				}
			}
		}
	}
	return kinds
}

// autoCompactWindow is CLAUDE_CODE_AUTO_COMPACT_WINDOW, in tokens, written
// as a count with an optional k or m, such as 400k; zero when unset or less
// than 100K, which Claude Code would not take.
func autoCompactWindow(getenv func(string) string) int {
	v := strings.ToLower(strings.TrimSpace(getenv("CLAUDE_CODE_AUTO_COMPACT_WINDOW")))
	scale := 1
	switch {
	case strings.HasSuffix(v, "k"):
		scale, v = 1_000, strings.TrimSuffix(v, "k")
	case strings.HasSuffix(v, "m"):
		scale, v = 1_000_000, strings.TrimSuffix(v, "m")
	}
	n, err := strconv.Atoi(v)
	if err != nil || n*scale < 100_000 {
		return 0
	}
	return n * scale
}

// columnsFrom is the terminal's width, which Claude Code gives in COLUMNS on
// every update; 80 when it is missing.
func columnsFrom(getenv func(string) string) int {
	if n, err := strconv.Atoi(getenv("COLUMNS")); err == nil && n > 0 {
		return n
	}
	return 80
}

// debugIsOn reads state.json for debug mode. Any trouble reading it means off:
// the line comes first.
func debugIsOn(e env) bool {
	s, _, err := readState(e)
	return err == nil && s.Debug.on(e.now())
}

// debugLine is one update in the log, at the debug level, in the glossary's
// words (docs/design/research-cli.md, Debugging).
type debugLine struct {
	Time       time.Time         `json:"time"`
	Level      string            `json:"level"`
	Msg        string            `json:"msg"`
	SessionID  string            `json:"session_id,omitempty"`
	Composite  string            `json:"composite"`
	Segments   map[string]string `json:"segments"`
	Normalized normalizedFacts   `json:"normalized_snapshot"`
	// HarnessSnapshot is what the harness sent, as it sent it; HarnessText
	// holds it instead when it is not JSON.
	HarnessSnapshot json.RawMessage `json:"harness_snapshot,omitempty"`
	HarnessText     string          `json:"harness_snapshot_text,omitempty"`
}

// normalizedFacts is what Luma HUD read from the harness snapshot, the facts
// that decide what shows.
type normalizedFacts struct {
	Model          string   `json:"model,omitempty"`
	ModelKey       string   `json:"model_key,omitempty"`
	Effort         string   `json:"effort,omitempty"`
	ContextKnown   bool     `json:"context_known"`
	ContextPercent float64  `json:"context_percent,omitempty"`
	ContextTokens  int      `json:"context_tokens,omitempty"`
	UsageWindows   bool     `json:"usage_windows"`
	FiveHour       *float64 `json:"five_hour_percent,omitempty"`
	CostUSD        *float64 `json:"cost_usd,omitempty"`
}

// logUpdate appends this update to the session's log. Best effort: a log that
// cannot be written never costs the line.
func logUpdate(e env, raw []byte, snap snapshot.Snapshot, composite string, segments map[string]string, maxTotal int64) {
	l := debugLine{
		Time:      e.now().UTC(),
		Level:     "debug",
		Msg:       "update",
		SessionID: snap.SessionID,
		Composite: composite,
		Segments:  segments,
		Normalized: normalizedFacts{
			Model:          snap.Model,
			ModelKey:       snap.ModelKey,
			Effort:         snap.Effort,
			ContextKnown:   snap.Context.Known,
			ContextPercent: snap.Context.UsedPercent,
			ContextTokens:  snap.Context.Tokens,
			UsageWindows:   snap.UsageWindows,
		},
	}
	if snap.FiveHour != nil {
		l.Normalized.FiveHour = &snap.FiveHour.UsedPercent
	}
	if snap.Cost != nil {
		l.Normalized.CostUSD = &snap.Cost.USD
	}
	if json.Valid(raw) {
		var compact bytes.Buffer
		if json.Compact(&compact, raw) == nil {
			l.HarnessSnapshot = compact.Bytes()
		}
	} else {
		l.HarnessText = string(raw)
	}
	data, err := json.Marshal(l)
	if err != nil {
		return
	}
	_ = appendLog(e, snap.SessionID, data, maxTotal)
}

// recordFailure keeps the last failure in the state directory for
// luma-hud doctor. Writing it is best effort: the line comes first.
func recordFailure(e env, reason error) {
	dir, err := config.StateDir(e.getenv)
	if err != nil {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	msg := fmt.Sprintf("%s\t%s\n", e.now().Format(time.RFC3339), strings.ReplaceAll(reason.Error(), "\n", "; "))
	_ = os.WriteFile(filepath.Join(dir, "last-failure"), []byte(msg), 0o600)
}

// settingsFailure is what was wrong in the settings file, for luma-hud
// doctor; unknown keys are only warned about there, not recorded (S7).
func settingsFailure(r config.Resolved) error {
	var errs []error
	for _, p := range r.Problems {
		if !p.Unknown {
			errs = append(errs, errors.New("settings: "+p.String()))
		}
	}
	return errors.Join(errs...)
}
