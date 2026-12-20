package main

import (
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

// tagline is the README's, word for word, as the style guide asks.
const tagline = "A heads-up display for your AI agent."

// groupHarness is the help heading for commands the harness runs.
const groupHarness = "FOR THE HARNESS"

// newRootCommand builds the command tree. Commands are built here, never in
// package variables or init (ADR-0016).
func newRootCommand(e env) *cobra.Command {
	root := &cobra.Command{
		Use:           "luma-hud",
		Short:         tagline,
		Version:       version(),
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	root.SetIn(e.stdin)
	root.SetOut(e.stdout)
	root.SetErr(e.stderr)
	root.SetVersionTemplate("luma-hud {{.Version}}\n")
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{Hidden: true})
	root.AddCommand(
		newInstallCommand(e),
		newDoctorCommand(e),
		newUninstallCommand(e),
		newRenderCommand(e),
		newDebugCommand(e),
		newSettingsCommand(e),
		newSetCommand(e),
		newUnsetCommand(e),
		newPrintCommand(e),
		newExplainCommand(e),
		newSegmentsCommand(e),
		newViewCommand(e),
	)
	root.SetHelpFunc(func(c *cobra.Command, _ []string) {
		_, _ = fmt.Fprint(c.OutOrStdout(), help(c))
	})
	return root
}

// help prints a command's help in the style guide's format
// (docs/policy/command-line-style-guide.md).
func help(c *cobra.Command) string {
	var b strings.Builder
	if c.HasParent() {
		fmt.Fprintf(&b, "%s\n\nUSAGE\n  %s\n", c.Short, c.UseLine())
		if c.Long != "" {
			fmt.Fprintf(&b, "\n%s", c.Long)
		}
		if c.HasAvailableSubCommands() {
			// In the order the command names, by use, as the style guide asks.
			b.WriteString("\nCOMMANDS\n")
			for _, name := range strings.Fields(c.Annotations["order"]) {
				if sub, _, err := c.Find([]string{name}); err == nil && sub != c && sub.IsAvailableCommand() {
					fmt.Fprintf(&b, "  %-17s %s\n", sub.Name(), sub.Short)
				}
			}
		}
		if c.HasAvailableLocalFlags() {
			fmt.Fprintf(&b, "\nFLAGS\n%s", c.LocalFlags().FlagUsages())
		}
		return b.String()
	}
	fmt.Fprintf(&b, "%s\n\nUSAGE\n  luma-hud <command> [flags]\n", tagline)
	for _, g := range helpLayoutFor() {
		fmt.Fprintf(&b, "\n%s\n", g.title)
		for _, name := range g.commands {
			if sub, _, err := c.Find([]string{name}); err == nil && sub != c {
				fmt.Fprintf(&b, "  %-17s %s\n", sub.Name(), sub.Short)
			}
		}
	}
	b.WriteString("\nFLAGS\n  --help            Show help for command\n  --version         Show version\n")
	b.WriteString("\nEXAMPLES\n  $ luma-hud install\n  $ luma-hud doctor\n")
	b.WriteString("\nLEARN MORE\n  Use `luma-hud <command> --help` for more about a command.\n  https://github.com/LumaWorkshop/luma-hud\n")
	return b.String()
}

// helpLayoutFor is the help's groups and their commands, in the style guide's
// order: by how often they are used, not alphabetically.
func helpLayoutFor() []helpGroup {
	return []helpGroup{
		{groupStart, []string{"install", "doctor", "uninstall"}},
		{groupSettings, []string{"print", "explain", "view", "segments", "settings", "set", "unset"}},
		{groupDebug, []string{"debug"}},
		{groupHarness, []string{"render"}},
	}
}

// helpGroup is one heading in the help.
type helpGroup struct {
	title    string
	commands []string
}

// version is the module version this binary was built from, or "dev".
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
