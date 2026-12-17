// Command luma-hud is Luma HUD: a heads-up display for your AI agent.
package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], env{
		stdin:  os.Stdin,
		stdout: os.Stdout,
		stderr: os.Stderr,
		getenv: os.Getenv,
		now:    time.Now,
	}))
}

// env is everything a command touches outside the process, so tests can
// replace it.
type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	getenv         func(string) string
	now            func() time.Time
}

// Exit codes, one set for the tool: 0 fine; 1 refused, or problems found;
// 2 could not run (ADR-0016).
const (
	exitOK      = 0
	exitCouldNt = 2
)

// run executes one command line and returns its exit code.
func run(args []string, e env) int {
	root := newRootCommand(e)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintln(e.stderr, "luma-hud: "+err.Error())
		return exitCouldNt
	}
	return exitOK
}
