package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/harness/claudecode"
	"github.com/lumaworkshop/luma-hud/internal/render"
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

// renderLine reads the harness snapshot and draws slim.core. It never fails:
// when nothing can be shown it returns the fallback line, and the reason is
// written for luma-hud doctor (R9).
func renderLine(e env) string {
	settings := config.Resolve(e.getenv)
	color := e.getenv("NO_COLOR") == ""

	snap, err := claudecode.Parse(e.stdin)
	if err != nil {
		recordFailure(e, err)
		return render.Fallback(color)
	}

	segs := render.Segments(settings.GaugeCells)
	view := render.SlimCore()
	var needs []collect.Kind
	for _, group := range view.Groups {
		for _, name := range group {
			needs = append(needs, segs[name].Needs...)
		}
	}
	values := collect.Gather(needs, e.now, snap, settings.Context, settings.Pace)

	line, failures, err := render.Draw(view, segs, render.Inputs(snap, values), render.Options{
		Separator:  settings.Separator,
		Color:      color,
		GaugeCells: settings.GaugeCells,
		Reach:      settings.StyleReach,
	})
	if len(failures) > 0 {
		recordFailure(e, errors.Join(failures...))
	}
	if err != nil {
		recordFailure(e, err)
		return render.Fallback(color)
	}
	return line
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
