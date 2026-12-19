package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/harness/claudecode"
	"github.com/lumaworkshop/luma-hud/internal/legacy/render"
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

// renderLine reads the harness snapshot and draws the slim view slim.default
// names. It never fails:
// when nothing can be shown it returns the fallback line, and the reason is
// written for luma-hud doctor (R9).
func renderLine(e env) string {
	resolved := config.Resolve(e.getenv)
	settings := resolved.Settings
	color := e.getenv("NO_COLOR") == "" && settings.Scheme != "none"
	if err := settingsFailure(resolved); err != nil {
		recordFailure(e, err)
	}

	raw, err := io.ReadAll(e.stdin)
	if err != nil {
		recordFailure(e, err)
		return render.Fallback(color)
	}
	debugOn := debugIsOn(e)
	snap, err := claudecode.Parse(bytes.NewReader(raw))
	if err != nil {
		recordFailure(e, err)
		line := render.Fallback(color)
		if debugOn {
			logUpdate(e, raw, snap, line, map[string]string{"all": "failed: " + err.Error()}, settings.LogMaxSize)
		}
		return line
	}

	segs := render.Segments(settings.GaugeCells, settings.BranchCap)
	view := render.ViewNamed(settings.View)
	var needs []collect.Kind
	for _, group := range view.Groups {
		for _, name := range group {
			if !settings.Disabled[name] {
				needs = append(needs, segs[name].Needs...)
			}
		}
	}
	values := collect.Gather(needs, collect.Sources{
		Clock:    e.now,
		Git:      collect.ReadGit,
		Deadline: settings.Deadline,
	}, snap, settings.Context, settings.Pace)

	in := render.Inputs(snap, values)
	opt := render.Options{
		Separator:  settings.Separator,
		Color:      color,
		GaugeCells: settings.GaugeCells,
		Reach:      settings.StyleReach,
		Disabled:   settings.Disabled,
		Columns:    columnsFrom(e.getenv),
	}
	line, failures, err := render.Draw(view, segs, in, opt)
	if len(failures) > 0 {
		recordFailure(e, errors.Join(failures...))
	}
	if err != nil {
		recordFailure(e, err)
		line = render.Fallback(color)
	}
	if debugOn {
		logUpdate(e, raw, snap, line, render.Explain(view, segs, in, opt), settings.LogMaxSize)
	}
	return line
}

// columnsFrom is the terminal's width, which Claude Code gives in COLUMNS on
// every update; 80 when it is missing (slim.core v5).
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
