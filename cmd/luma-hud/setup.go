package main

import (
	"encoding/json"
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

// groupStart is the help heading for setting up.
const groupStart = "GETTING STARTED"

// scopeFlags are the flags that choose a settings file.
type scopeFlags struct {
	project, local bool
}

func (f *scopeFlags) add(c *cobra.Command) {
	c.Flags().BoolVar(&f.project, "project", false, "This project's settings, committed and shared with the team")
	c.Flags().BoolVar(&f.local, "local", false, "This project's local settings, just for you")
	c.MarkFlagsMutuallyExclusive("project", "local")
}

func (f *scopeFlags) scope() claudecode.Scope {
	switch {
	case f.project:
		return claudecode.Project
	case f.local:
		return claudecode.Local
	default:
		return claudecode.User
	}
}

// flag is the scope's flag, with a leading space, or nothing for the user.
func scopeFlag(s claudecode.Scope) string {
	if s == claudecode.User {
		return ""
	}
	return " --" + s.String()
}

func newInstallCommand(e env) *cobra.Command {
	var flags scopeFlags
	var replace bool
	c := &cobra.Command{
		Use:         "install",
		Short:       "Show Luma HUD in Claude Code's status line",
		Annotations: map[string]string{"group": groupStart},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return install(e, c.OutOrStdout(), flags.scope(), replace)
		},
	}
	flags.add(c)
	c.Flags().BoolVar(&replace, "replace", false, "Replace another status line, keeping it for uninstall to restore")
	return c
}

func newUninstallCommand(e env) *cobra.Command {
	var flags scopeFlags
	c := &cobra.Command{
		Use:         "uninstall",
		Short:       "Remove Luma HUD from Claude Code's status line",
		Annotations: map[string]string{"group": groupStart},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return uninstall(e, c.OutOrStdout(), flags.scope())
		},
	}
	flags.add(c)
	return c
}

func install(e env, w io.Writer, scope claudecode.Scope, replace bool) error {
	path, err := settingsPath(e, scope)
	if err != nil {
		return err
	}
	s, err := claudecode.ReadSettings(path)
	if err != nil {
		return err
	}
	shown := tilde(e, path)
	command := claudecode.WithFallback(statusCommand(e, scope))
	entry := claudecode.OurStatusLine(command)
	current := s.StatusLine()

	if current != nil && claudecode.IsOurs(current) && claudecode.Command(current) == command {
		_, _ = fmt.Fprintf(w, "Luma HUD is Claude Code's status line\n  in %s\n  runs %s\n", shown, command)
		if scope == claudecode.Project {
			warnIfNotOnPath(e, w)
		}
		return nil
	}
	if current != nil && !claudecode.IsOurs(current) && !replace {
		_, _ = fmt.Fprintf(w, "Another status line is set\n  in %s: %s\n\nReplace it, keeping a copy for uninstall to restore, with:\n  luma-hud install --replace%s\n",
			shown, claudecode.Command(current), scopeFlag(scope))
		return exitError(exitRefused)
	}
	if current != nil && !claudecode.IsOurs(current) {
		if err := keepReplaced(e, path, current); err != nil {
			return fmt.Errorf("keeping the status line it replaces: %w", err)
		}
	}
	s.SetStatusLine(entry)
	if err := s.Write(path); err != nil {
		return fmt.Errorf("writing %s: %w", shown, err)
	}
	_, _ = fmt.Fprintf(w, "Luma HUD is Claude Code's status line\n  in %s\n  runs %s\n", shown, command)
	switch {
	case current == nil:
	case claudecode.IsOurs(current):
		_, _ = fmt.Fprintf(w, "  updated from %s\n", claudecode.Command(current))
	default:
		_, _ = fmt.Fprintf(w, "  replaced %s, kept for uninstall to restore\n", claudecode.Command(current))
	}
	if scope == claudecode.Project {
		_, _ = fmt.Fprintln(w, "\nThis file is shared: teammates without Luma HUD see where to get it.")
		warnIfNotOnPath(e, w)
		return nil
	}
	_, _ = fmt.Fprintf(w, "\nIf a dotfiles manager owns this file, add the entry there instead:\n  \"statusLine\": %s\n", entry)
	return nil
}

// statusCommand is the command install writes. A shared project file names
// luma-hud alone, found on each person's PATH; the user's and local files
// name this luma-hud by its path, relative to home where it can be, so the
// status line works whatever Claude Code's PATH is, and no username is
// written.
func statusCommand(e env, scope claudecode.Scope) string {
	if scope == claudecode.Project {
		return claudecode.RenderCommand
	}
	exe, err := e.executable()
	if err != nil {
		return claudecode.RenderCommand
	}
	// Not resolved: the entry names the path that is run, such as a link a
	// package manager or scripts/dev-install keeps current, so an upgrade
	// behind the link needs no new entry.
	home := e.getenv("HOME")
	if !strings.HasPrefix(exe, home+string(filepath.Separator)) {
		// A home folder reached through a symlink still matches.
		if resolved, err := filepath.EvalSymlinks(home); err == nil {
			home = resolved
		}
	}
	return claudecode.CommandFor(exe, home)
}

func uninstall(e env, w io.Writer, scope claudecode.Scope) error {
	path, err := settingsPath(e, scope)
	if err != nil {
		return err
	}
	s, err := claudecode.ReadSettings(path)
	if err != nil {
		return err
	}
	shown := tilde(e, path)
	current := s.StatusLine()
	if current == nil || !claudecode.IsOurs(current) {
		_, _ = fmt.Fprintf(w, "Luma HUD is not Claude Code's status line\n  in %s\n", shown)
		if current != nil {
			_, _ = fmt.Fprintf(w, "  %s is set there, and is left as it is\n", claudecode.Command(current))
		}
		return nil
	}
	previous, err := takeReplaced(e, path)
	if err != nil {
		return fmt.Errorf("reading the status line it replaced: %w", err)
	}
	if previous != nil {
		s.SetStatusLine(previous)
	} else {
		s.RemoveStatusLine()
	}
	if err := s.Write(path); err != nil {
		return fmt.Errorf("writing %s: %w", shown, err)
	}
	_, _ = fmt.Fprintf(w, "Luma HUD is no longer Claude Code's status line\n  in %s\n", shown)
	if previous != nil {
		_, _ = fmt.Fprintf(w, "  restored %s\n", claudecode.Command(previous))
	}
	return nil
}

func settingsPath(e env, scope claudecode.Scope) (string, error) {
	cwd, err := e.getwd()
	if err != nil {
		return "", err
	}
	return claudecode.SettingsPath(scope, e.getenv, cwd)
}

// tilde shortens the home folder to ~ for showing.
func tilde(e env, path string) string {
	if home := e.getenv("HOME"); home != "" && strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + path[len(home):]
	}
	return path
}

// installFile holds what install needs to remember, in the state
// directory (ADR-0008). It is state, not cache: deleting it loses the status
// lines install replaced.
const installFile = "install.json"

// installRecord is install.json's contents.
type installRecord struct {
	// ReplacedStatusLines are the status lines install replaced, by the
	// settings file they were in, for uninstall to restore.
	ReplacedStatusLines map[string]json.RawMessage `json:"replaced_status_lines,omitempty"`
}

func readInstall(e env) (installRecord, string, error) {
	dir, err := config.StateDir(e.getenv)
	if err != nil {
		return installRecord{}, "", err
	}
	file := filepath.Join(dir, installFile)
	var r installRecord
	data, err := os.ReadFile(filepath.Clean(file))
	if errors.Is(err, fs.ErrNotExist) {
		return r, file, nil
	}
	if err != nil {
		return installRecord{}, "", err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return installRecord{}, "", fmt.Errorf("reading %s: %w", file, err)
	}
	return r, file, nil
}

// writeInstall writes install.json, or removes it when there is nothing to
// remember.
func writeInstall(file string, r installRecord) error {
	if len(r.ReplacedStatusLines) == 0 {
		err := os.Remove(file)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(file, append(data, '\n'), 0o600)
}

func keepReplaced(e env, path string, entry json.RawMessage) error {
	r, file, err := readInstall(e)
	if err != nil {
		return err
	}
	if r.ReplacedStatusLines == nil {
		r.ReplacedStatusLines = map[string]json.RawMessage{}
	}
	r.ReplacedStatusLines[path] = entry
	return writeInstall(file, r)
}

func takeReplaced(e env, path string) (json.RawMessage, error) {
	r, file, err := readInstall(e)
	if err != nil {
		return nil, err
	}
	entry, ok := r.ReplacedStatusLines[path]
	if !ok {
		return nil, nil
	}
	delete(r.ReplacedStatusLines, path)
	return entry, writeInstall(file, r)
}

// onPath reports whether luma-hud can be found on PATH, as Claude Code
// would look for it.
func onPath(e env) bool {
	for _, dir := range filepath.SplitList(e.getenv("PATH")) {
		if runnable(filepath.Join(dir, "luma-hud")) {
			return true
		}
	}
	return false
}

func warnIfNotOnPath(e env, w io.Writer) {
	if onPath(e) {
		return
	}
	dir := "<the folder luma-hud is in>"
	if exe, err := e.executable(); err == nil {
		dir = filepath.Dir(exe)
	}
	_, _ = fmt.Fprintf(w, "\nluma-hud is not on your PATH, so Claude Code cannot run it.\nAdd its folder to your PATH with:\n  export PATH=\"$PATH:%s\"\n", dir)
}
