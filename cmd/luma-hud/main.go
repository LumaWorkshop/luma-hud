// Command luma-hud is Luma HUD: a heads-up display for your AI agent.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], env{
		stdin:      os.Stdin,
		stdout:     os.Stdout,
		stderr:     os.Stderr,
		getenv:     os.Getenv,
		now:        time.Now,
		getwd:      os.Getwd,
		executable: os.Executable,
		isTerminal: func() bool { return isTerminal(os.Stdout) },
	}))
}

// env is everything a command touches outside the process, so tests can
// replace it.
type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	getenv         func(string) string
	now            func() time.Time
	getwd          func() (string, error)
	executable     func() (string, error)
	isTerminal     func() bool
}

// isTerminal reports whether f is a terminal rather than a pipe or file.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// Exit codes, one set for the tool: 0 fine; 1 refused, or problems found;
// 2 could not run (ADR-0016).
const (
	exitOK      = 0
	exitRefused = 1
	exitCouldNt = 2
)

// exitError ends a command with a code after it has printed its own message.
type exitError int

func (c exitError) Error() string { return fmt.Sprintf("exit %d", int(c)) }

// run executes one command line and returns its exit code.
func run(args []string, e env) int {
	root := newRootCommand(e)
	root.SetArgs(args)
	err := root.Execute()
	var code exitError
	switch {
	case err == nil:
		return exitOK
	case errors.As(err, &code):
		return int(code)
	default:
		_, _ = fmt.Fprintln(e.stderr, "luma-hud: "+err.Error())
		return exitCouldNt
	}
}
