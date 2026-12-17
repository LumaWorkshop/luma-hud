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
	root.AddCommand(newRenderCommand(e))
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
		if c.HasAvailableLocalFlags() {
			fmt.Fprintf(&b, "\nFLAGS\n%s", c.LocalFlags().FlagUsages())
		}
		return b.String()
	}
	fmt.Fprintf(&b, "%s\n\nUSAGE\n  luma-hud <command> [flags]\n", tagline)
	groups := map[string][]*cobra.Command{}
	var order []string
	for _, sub := range c.Commands() {
		if sub.Hidden {
			continue
		}
		g := sub.Annotations["group"]
		if _, seen := groups[g]; !seen {
			order = append(order, g)
		}
		groups[g] = append(groups[g], sub)
	}
	for _, g := range order {
		fmt.Fprintf(&b, "\n%s\n", g)
		for _, sub := range groups[g] {
			fmt.Fprintf(&b, "  %-17s %s\n", sub.Name(), sub.Short)
		}
	}
	b.WriteString("\nFLAGS\n  --help            Show help for command\n  --version         Show version\n")
	b.WriteString("\nLEARN MORE\n  Use `luma-hud <command> --help` for more about a command.\n  https://github.com/LumaWorkshop/luma-hud\n")
	return b.String()
}

// version is the module version this binary was built from, or "dev".
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
