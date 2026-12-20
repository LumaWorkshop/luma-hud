package main

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// givens are --given's values, by segment name, laid over an update's data
// before it is drawn: "print with this setting, given this data" (ADR-0021;
// agent-interface/plan.md, choice 5). They change nothing saved.
type givens map[string]string

// parseGivens splits --given's segment=value pairs, and refuses a name that
// gives no value of its own.
func parseGivens(pairs []string) (givens, error) {
	g := givens{}
	for _, p := range pairs {
		name, value, ok := strings.Cut(p, "=")
		if !ok {
			return nil, fmt.Errorf("--given takes segment=value, such as --given git.branch=PROJ-1234-fix-login; got %s", p)
		}
		if !slices.Contains(givableNames(), name) {
			return nil, fmt.Errorf("--given cannot take %s\n  it takes: %s", name, strings.Join(givableNames(), ", "))
		}
		g[name] = value
	}
	return g, nil
}

// givableNames are the segments whose value --given can replace; labels
// and arrows follow the value they go with.
func givableNames() []string {
	return []string{"model.name", "model.effort", "context.tokens", "context.percent", "context.gauge",
		"context.window", "usage.five_hour", "usage.seven_day", "cost.session", "project.folder_name",
		"git.branch", "git.dirty", "git.detached", "git.commits_behind", "git.commits_ahead"}
}

// apply lays the givens over the snapshot, and over the collection's
// sources: the auto-compact window, and Git once read.
func (g givens) apply(snap *snapshot.Snapshot, src *collect.Sources) error {
	if len(g) == 0 {
		return nil
	}
	for name, v := range g {
		var err error
		switch name {
		case "model.name":
			snap.Model = v
		case "model.effort":
			snap.Effort = v
		case "context.tokens":
			err = givenTokens(snap, v, src.AutoCompactWindow)
		case "context.percent", "context.gauge":
			err = givenPercent(snap, v)
		case "context.window":
			src.AutoCompactWindow, err = tokens(v)
		case "usage.five_hour":
			snap.FiveHour, err = givenWindow(snap.FiveHour, v)
			snap.UsageWindows = true
		case "usage.seven_day":
			snap.SevenDay, err = givenWindow(snap.SevenDay, v)
			snap.UsageWindows = true
		case "cost.session":
			var usd float64
			usd, err = strconv.ParseFloat(strings.TrimPrefix(v, "$"), 64)
			snap.Cost = &snapshot.Cost{USD: usd}
		case "project.folder_name":
			snap.ProjectDir = "/" + v
		}
		if err != nil {
			return fmt.Errorf("--given %s=%s: %w", name, v, err)
		}
	}
	return g.applyGit(src)
}

// applyGit lays the Git givens over what Git reads, so the rest stays true.
func (g givens) applyGit(src *collect.Sources) error {
	var set []func(*collect.Git)
	for name, v := range g {
		switch name {
		case "git.branch":
			set = append(set, func(r *collect.Git) { r.Branch, r.Detached = v, false })
		case "git.dirty", "git.detached":
			on, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("--given %s=%s: true or false", name, v)
			}
			if name == "git.dirty" {
				set = append(set, func(r *collect.Git) {
					r.Dirty = map[bool]collect.Dirtiness{true: collect.Dirty, false: collect.Clean}[on]
				})
				continue
			}
			set = append(set, func(r *collect.Git) {
				r.Detached = on
				if on && r.Commit == "" {
					r.Commit = "a1b2c3d"
				}
			})
		case "git.commits_behind", "git.commits_ahead":
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return fmt.Errorf("--given %s=%s: a count of commits", name, v)
			}
			behind := name == "git.commits_behind"
			set = append(set, func(r *collect.Git) {
				r.Upstream = true
				if behind {
					r.Behind = n
				} else {
					r.Ahead = n
				}
			})
		}
	}
	if len(set) == 0 {
		return nil
	}
	read := src.Git
	src.Git = func(ctx context.Context, dir string) collect.Git {
		r := read(ctx, dir)
		r.Known = true
		for _, f := range set {
			f(&r)
		}
		return r
	}
	return nil
}

// givenTokens sets context used in tokens, keeping its share in step, so
// the auto-compact window Luma HUD works out stays the same.
func givenTokens(snap *snapshot.Snapshot, v string, window int) error {
	n, err := tokens(v)
	if err != nil {
		return err
	}
	c := &snap.Context
	switch {
	case c.Known && c.Tokens > 0:
		c.UsedPercent = c.UsedPercent * float64(n) / float64(c.Tokens)
	case window > 0:
		c.UsedPercent = float64(n) / float64(window) * 100
	default:
		c.UsedPercent = float64(n) / 200_000 * 100
	}
	c.Known, c.Tokens = true, n
	return nil
}

// givenPercent sets context used as a share, keeping tokens in step.
func givenPercent(snap *snapshot.Snapshot, v string) error {
	p, err := strconv.ParseFloat(strings.TrimSuffix(v, "%"), 64)
	if err != nil || p < 0 || p > 100 {
		return fmt.Errorf("a share from 0 to 100")
	}
	c := &snap.Context
	if c.Known && c.UsedPercent > 0 {
		c.Tokens = int(float64(c.Tokens) * p / c.UsedPercent)
	}
	c.Known, c.UsedPercent = true, p
	return nil
}

// givenWindow sets a usage window's share used, keeping its reset time.
func givenWindow(w *snapshot.Window, v string) (*snapshot.Window, error) {
	p, err := strconv.ParseFloat(strings.TrimSuffix(v, "%"), 64)
	if err != nil || p < 0 || p > 100 {
		return w, fmt.Errorf("a share from 0 to 100")
	}
	out := snapshot.Window{UsedPercent: p}
	if w != nil {
		out.ResetsAt = w.ResetsAt
	}
	return &out, nil
}

// tokens reads a count of tokens: 340000, 340K or 1M.
func tokens(v string) (int, error) {
	scale := 1.0
	switch {
	case strings.HasSuffix(strings.ToUpper(v), "K"):
		scale, v = 1_000, v[:len(v)-1]
	case strings.HasSuffix(strings.ToUpper(v), "M"):
		scale, v = 1_000_000, v[:len(v)-1]
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("a count of tokens, such as 340000 or 340K")
	}
	return int(n * scale), nil
}
