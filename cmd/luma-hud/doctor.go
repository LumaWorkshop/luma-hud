package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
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

// What a check found, each shown as a bracketed word, as the Luma family's
// doctor commands show it.
const (
	checkOK      = "ok"
	checkWarning = "warning" // matters, but Luma HUD still works
	checkProblem = "problem" // Luma HUD cannot work properly
	checkSkipped = "skipped" // could not be checked, with why
)

// checkColor is the color of each result's word: green, yellow, red, dim.
func checkColor(status string) string {
	switch status {
	case checkOK:
		return "32"
	case checkWarning:
		return "33"
	case checkProblem:
		return "31"
	default:
		return "2"
	}
}

// checkResult is one thing doctor checked.
type checkResult struct {
	name   string
	status string
	detail string
	fix    string // a command that runs as written
}

func doctor(e env, w io.Writer) error {
	line, exe := statusLineCheck(e)
	checks := []checkResult{line, commandCheck(e, exe)}
	checks = append(checks, settingsChecks(e)...)
	checks = append(checks, viewCheck(e), skillCheck(e), lastRenderCheck(e))

	problems, warnings := 0, 0
	for _, c := range checks {
		switch c.status {
		case checkProblem:
			problems++
		case checkWarning:
			warnings++
		}
	}
	writeDoctor(w, checks, problems, warnings, colorOut(e))
	if problems > 0 {
		return exitError(exitRefused)
	}
	return nil
}

// writeDoctor prints the results as a table, each fix beneath its row.
func writeDoctor(w io.Writer, checks []checkResult, problems, warnings int, color bool) {
	_, _ = fmt.Fprintf(w, "%-10s %-20s %s\n", "RESULT", "CHECK", "FOUND")
	for _, c := range checks {
		word := "[" + c.status + "]"
		pad := strings.Repeat(" ", max(10-len(word), 0))
		if color {
			word = "\x1b[" + checkColor(c.status) + "m" + word + "\x1b[0m"
		}
		_, _ = fmt.Fprintf(w, "%s%s %-20s %s\n", word, pad, c.name, c.detail)
		if c.fix != "" && (c.status == checkProblem || c.status == checkWarning) {
			_, _ = fmt.Fprintf(w, "%32sFix it with: %s\n", "", c.fix)
		}
	}
	_, _ = fmt.Fprintln(w)
	switch {
	case problems > 0:
		_, _ = fmt.Fprintf(w, "%s found, and %s.\n", plural(problems, "problem"), plural(warnings, "warning"))
	case warnings > 0:
		_, _ = fmt.Fprintf(w, "All checks passed, with %s.\n", plural(warnings, "warning"))
	default:
		_, _ = fmt.Fprintln(w, "All checks passed.")
	}
}

// plural is n and noun, with an s unless n is 1.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// viewCheck says the view in effect, and warns when view.active names a
// view that no longer exists, so balanced is drawn in its place.
func viewCheck(e env) checkResult {
	c := checkResult{name: "view"}
	v := config.Resolve(e.getenv).View
	if v.Missing != "" {
		c.status = checkWarning
		c.detail = fmt.Sprintf("view.active is %s, which doesn't exist; using %s", v.Missing, v.Name)
		c.fix = "luma-hud view load " + config.DefaultView
		return c
	}
	c.status, c.detail = checkOK, v.Name
	if v.Preset {
		c.detail += " (preset)"
	}
	return c
}

// skillCheck finds the hud skill, the person's or the project's, and warns
// when it differs from the one built into this luma-hud, as after an
// upgrade that did not run install.
func skillCheck(e env) checkResult {
	c := checkResult{name: "hud skill"}
	for _, scope := range []claudecode.Scope{claudecode.User, claudecode.Project} {
		dir, err := skillPath(e, scope)
		if err != nil {
			continue
		}
		if target, err := os.Readlink(dir); err == nil {
			c.status, c.detail = checkOK, tilde(e, dir)+", linked to "+tilde(e, target)
			return c
		}
		switch skillState(dir) {
		case skillSame:
			c.status, c.detail = checkOK, tilde(e, dir)
			return c
		case skillDiffers:
			c.status, c.detail = checkWarning, tilde(e, dir)+" is from another version of luma-hud"
			c.fix = "luma-hud install" + scopeFlag(scope)
			return c
		}
	}
	c.status, c.detail = checkSkipped, "not installed; add it with: luma-hud install"
	return c
}

// colorOut reports whether a person's terminal should get color: standard
// output is a terminal, and NO_COLOR is not set.
func colorOut(e env) bool {
	return e.getenv("NO_COLOR") == "" && e.isTerminal != nil && e.isTerminal()
}

// statusLineCheck finds the status line Claude Code will use, the local
// settings over the project's over the user's. It returns how the entry
// names luma-hud, if it is Luma HUD's.
func statusLineCheck(e env) (checkResult, string) {
	c := checkResult{name: "status line"}
	for _, scope := range []claudecode.Scope{claudecode.Local, claudecode.Project, claudecode.User} {
		path, err := settingsPath(e, scope)
		if err != nil {
			continue
		}
		s, err := claudecode.ReadSettings(path)
		if err != nil {
			c.status, c.detail = checkProblem, err.Error()
			return c, ""
		}
		entry := s.StatusLine()
		if entry == nil {
			continue
		}
		exe, ours := claudecode.ExecutableOf(entry)
		if !ours {
			c.status = checkProblem
			c.detail = "another, in " + tilde(e, path) + ": " + claudecode.Command(entry)
			c.fix = "luma-hud install --replace" + scopeFlag(scope)
			return c, ""
		}
		c.status = checkOK
		c.detail = "Luma HUD, in " + tilde(e, path)
		return c, exe
	}
	c.status, c.detail, c.fix = checkProblem, "not set up", "luma-hud install"
	return c, ""
}

// commandCheck checks Claude Code can run the luma-hud the status line names.
func commandCheck(e env, exe string) checkResult {
	c := checkResult{name: "luma-hud command"}
	switch {
	case exe == "":
		c.status, c.detail = checkSkipped, "no Luma HUD status line to check"
	case exe == "luma-hud":
		if onPath(e) {
			c.status, c.detail = checkOK, "found on PATH"
			return c
		}
		c.status, c.detail = checkProblem, "not on PATH, so Claude Code cannot run it"
		dir := "<the folder luma-hud is in>"
		if self, err := e.executable(); err == nil {
			dir = filepath.Dir(self)
		}
		c.fix = `export PATH="$PATH:` + dir + `"`
	case runnable(claudecode.Expand(exe, e.getenv("HOME"))):
		c.status, c.detail = checkOK, exe+" runs"
	default:
		c.status, c.detail, c.fix = checkProblem, exe+" is not there", "luma-hud install"
	}
	return c
}

// settingsChecks reports what is wrong in config.toml, one row each: a
// mistake that loses the file or a value is a problem, an unknown key a
// warning (S7). The line itself never shows a settings error.
func settingsChecks(e env) []checkResult {
	r := config.Resolve(e.getenv)
	if r.Path == "" {
		return []checkResult{{name: "settings", status: checkSkipped, detail: "no home folder to find config.toml in"}}
	}
	path := tilde(e, r.Path)
	if len(r.Problems) == 0 {
		if _, err := os.Stat(r.Path); err != nil {
			return []checkResult{{name: "settings", status: checkOK, detail: "the defaults; no config.toml"}}
		}
		return []checkResult{{name: "settings", status: checkOK, detail: path}}
	}
	var checks []checkResult
	for _, p := range r.Problems {
		c := checkResult{name: "settings", status: checkProblem, detail: "config.toml " + p.String()}
		switch {
		case p.Unknown:
			c.status = checkWarning
			c.detail = "config.toml: " + p.String()
		case p.Key != "":
			c.detail = "config.toml: " + p.String() + "; using the default"
			c.fix = "luma-hud unset " + p.Key
		}
		checks = append(checks, c)
	}
	return checks
}

// lastRenderCheck reports the last time the status line could not be drawn.
func lastRenderCheck(e env) checkResult {
	c := checkResult{name: "last render"}
	when, reason, ok := lastFailure(e)
	if !ok {
		c.status, c.detail = checkOK, "no failure recorded"
		return c
	}
	c.status, c.detail = checkWarning, "failed at "+when+": "+reason
	return c
}

// runnable reports whether a path is an executable file.
func runnable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0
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
