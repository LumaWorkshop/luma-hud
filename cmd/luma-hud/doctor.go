package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/harness/claudecode"
)

func newDoctorCommand(e env) *cobra.Command {
	return &cobra.Command{
		Use:         "doctor",
		Short:       "Check the setup and explain the last failure",
		Annotations: map[string]string{"group": groupStart},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return doctor(e, c.OutOrStdout())
		},
	}
}

// check is one line of doctor's report, and the command that fixes it.
type check struct {
	ok     bool
	name   string
	detail string
	leadIn string
	fix    string
}

func doctor(e env, w io.Writer) error {
	line, exe := statusLineCheck(e)
	checks := []check{line}
	if exe == "luma-hud" {
		checks = append(checks, pathCheck(e))
	}
	problems := 0
	for _, c := range checks {
		if !c.ok {
			problems++
		}
	}
	switch problems {
	case 0:
		_, _ = fmt.Fprintln(w, "Luma HUD is set up")
	case 1:
		_, _ = fmt.Fprintln(w, "Luma HUD has 1 problem")
	default:
		_, _ = fmt.Fprintf(w, "Luma HUD has %d problems\n", problems)
	}
	for _, c := range checks {
		state := "ok"
		if !c.ok {
			state = "problem"
		}
		_, _ = fmt.Fprintf(w, "  %-8s %-12s %s\n", state, c.name, c.detail)
	}
	if when, reason, ok := lastFailure(e); ok {
		_, _ = fmt.Fprintf(w, "  %-8s %-12s %s: %s\n", "", "last failure", when, reason)
	}
	_, _ = fmt.Fprintf(w, "  %-8s %-12s %s\n", "", "version", version())
	for _, c := range checks {
		if !c.ok && c.fix != "" {
			_, _ = fmt.Fprintf(w, "\n%s:\n  %s\n", c.leadIn, c.fix)
		}
	}
	if problems > 0 {
		return exitError(exitRefused)
	}
	return nil
}

// statusLineCheck finds the status line Claude Code will use, the local
// settings over the project's over the user's, and checks the luma-hud it
// names can be run. It returns how the entry names luma-hud.
func statusLineCheck(e env) (check, string) {
	c := check{name: "status line", leadIn: "Set it up with", fix: "luma-hud install"}
	for _, scope := range []claudecode.Scope{claudecode.Local, claudecode.Project, claudecode.User} {
		path, err := settingsPath(e, scope)
		if err != nil {
			continue
		}
		s, err := claudecode.ReadSettings(path)
		if err != nil {
			c.detail = err.Error()
			c.leadIn, c.fix = "Fix the file, then check again with", "luma-hud doctor"
			return c, ""
		}
		entry := s.StatusLine()
		if entry == nil {
			continue
		}
		exe, ours := claudecode.ExecutableOf(entry)
		if !ours {
			c.detail = tilde(e, path) + " runs " + claudecode.Command(entry) + ", not Luma HUD"
			c.leadIn = "Replace it, keeping a copy for uninstall to restore, with"
			c.fix = "luma-hud install --replace" + scopeFlag(scope)
			return c, ""
		}
		if exe != "luma-hud" && !runnable(claudecode.Expand(exe, e.getenv("HOME"))) {
			c.detail = tilde(e, path) + " runs " + exe + ", which is not there"
			c.leadIn = "Point it at this luma-hud with"
			c.fix = "luma-hud install" + scopeFlag(scope)
			return c, exe
		}
		c.ok = true
		c.detail = tilde(e, path) + " runs " + claudecode.Command(entry)
		return c, exe
	}
	c.detail = "not set up: Claude Code shows no Luma HUD"
	return c, ""
}

// runnable reports whether a path is an executable file.
func runnable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0
}

func pathCheck(e env) check {
	c := check{name: "on the path"}
	if onPath(e) {
		c.ok = true
		c.detail = "Claude Code can run luma-hud"
		return c
	}
	c.detail = "luma-hud is not on PATH, so Claude Code cannot run it"
	c.leadIn = "Add its folder to your PATH with"
	dir := "<the folder luma-hud is in>"
	if exe, err := e.executable(); err == nil {
		dir = filepath.Dir(exe)
	}
	c.fix = `export PATH="$PATH:` + dir + `"`
	return c
}

// lastFailure reads the failure render last recorded.
func lastFailure(e env) (when, reason string, ok bool) {
	dir, err := config.StateDir(e.getenv)
	if err != nil {
		return "", "", false
	}
	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "last-failure")))
	if errors.Is(err, fs.ErrNotExist) || err != nil {
		return "", "", false
	}
	when, reason, found := strings.Cut(strings.TrimSpace(string(data)), "\t")
	if !found {
		return "", "", false
	}
	return when, reason, true
}
