package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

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
	var replace, noSkill bool
	c := &cobra.Command{
		Use:         "install",
		Short:       "Show Luma HUD in Claude Code's status line",
		Annotations: map[string]string{"group": groupStart},
		Args:        cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return install(e, c.OutOrStdout(), flags.scope(), replace, !noSkill)
		},
	}
	flags.add(c)
	c.Flags().BoolVar(&replace, "replace", false, "Replace another status line, keeping it for uninstall to restore")
	c.Flags().BoolVar(&noSkill, "no-skill", false, "Leave out the hud skill, which lets you change the status line by asking Claude")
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

func install(e env, w io.Writer, scope claudecode.Scope, replace, withSkill bool) error {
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
		if withSkill {
			added, err := allowLumaHUD(e, &s, path)
			if err != nil {
				return err
			}
			if added {
				if err := s.Write(path); err != nil {
					return fmt.Errorf("writing %s: %w", shown, err)
				}
			}
			if err := installSkill(e, w, scope, added); err != nil {
				return err
			}
		}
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
	added := false
	if withSkill {
		if added, err = allowLumaHUD(e, &s, path); err != nil {
			return err
		}
	}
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
	if withSkill {
		if err := installSkill(e, w, scope, added); err != nil {
			return err
		}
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
	return uninstallSkill(e, w, scope, path)
}

// allowLumaHUD adds the rule that lets the skill run luma-hud in any turn,
// remembering it was install's, so uninstall takes out only its own.
func allowLumaHUD(e env, s *claudecode.Settings, path string) (bool, error) {
	added, err := s.Allow(allowRule)
	if err != nil || !added {
		return false, err
	}
	st, file, err := readState(e)
	if err != nil {
		return false, err
	}
	if !slices.Contains(st.Install.AllowRules, path) {
		st.Install.AllowRules = append(st.Install.AllowRules, path)
	}
	return true, writeState(file, st)
}

// installSkill writes the hud skill for the scope, and says so.
func installSkill(e env, w io.Writer, scope claudecode.Scope, allowed bool) error {
	dir, err := skillPath(e, scope)
	if err != nil {
		return err
	}
	if target, err := os.Readlink(dir); err == nil {
		// A maintainer's link to their clone (scripts/dev-install): the
		// clone is the skill, and install never writes through the link.
		_, _ = fmt.Fprintf(w, "\nThe hud skill: ask Claude to change your status line, or type /hud\n  in %s, linked to %s: left as it is\n", tilde(e, dir), tilde(e, target))
		if allowed {
			_, _ = fmt.Fprintf(w, "  allowed to run luma-hud without asking: %s\n", allowRule)
		}
		return nil
	}
	before := skillState(dir)
	if before != skillSame {
		if err := writeSkill(dir); err != nil {
			return fmt.Errorf("writing the hud skill: %w", err)
		}
		st, file, err := readState(e)
		if err != nil {
			return err
		}
		if !slices.Contains(st.Install.Skills, dir) {
			st.Install.Skills = append(st.Install.Skills, dir)
			if err := writeState(file, st); err != nil {
				return err
			}
		}
	}
	verb := map[string]string{skillMissing: "added", skillDiffers: "updated", skillSame: "already there"}[before]
	_, _ = fmt.Fprintf(w, "\nThe hud skill: ask Claude to change your status line, or type /hud\n  in %s, %s\n", tilde(e, dir), verb)
	if allowed {
		_, _ = fmt.Fprintf(w, "  allowed to run luma-hud without asking: %s\n", allowRule)
	}
	return nil
}

// uninstallSkill removes the skill and the allow rule, if install added
// them for this scope.
func uninstallSkill(e env, w io.Writer, scope claudecode.Scope, path string) error {
	st, file, err := readState(e)
	if err != nil {
		return err
	}
	dir, err := skillPath(e, scope)
	if err != nil {
		return err
	}
	if slices.Contains(st.Install.Skills, dir) {
		if err := removeSkill(dir); err != nil {
			return fmt.Errorf("removing the hud skill: %w", err)
		}
		st.Install.Skills = slices.DeleteFunc(st.Install.Skills, func(d string) bool { return d == dir })
		_, _ = fmt.Fprintf(w, "  removed the hud skill from %s\n", tilde(e, dir))
	}
	if slices.Contains(st.Install.AllowRules, path) {
		s, err := claudecode.ReadSettings(path)
		if err != nil {
			return err
		}
		if removed, err := s.Disallow(allowRule); err == nil && removed {
			if err := s.Write(path); err != nil {
				return err
			}
		}
		st.Install.AllowRules = slices.DeleteFunc(st.Install.AllowRules, func(p string) bool { return p == path })
	}
	return writeState(file, st)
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

// keepReplaced remembers a status line install replaced, in state.json.
func keepReplaced(e env, path string, entry json.RawMessage) error {
	s, file, err := readState(e)
	if err != nil {
		return err
	}
	if s.Install.ReplacedStatusLines == nil {
		s.Install.ReplacedStatusLines = map[string]json.RawMessage{}
	}
	s.Install.ReplacedStatusLines[path] = entry
	return writeState(file, s)
}

// takeReplaced returns and forgets the status line install replaced in path.
func takeReplaced(e env, path string) (json.RawMessage, error) {
	s, file, err := readState(e)
	if err != nil {
		return nil, err
	}
	entry, ok := s.Install.ReplacedStatusLines[path]
	if !ok {
		return nil, nil
	}
	delete(s.Install.ReplacedStatusLines, path)
	return entry, writeState(file, s)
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
