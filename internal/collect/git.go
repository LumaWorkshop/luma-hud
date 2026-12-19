package collect

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Git is what the branch segment needs from the repository the session works
// in. Known is false outside a repository.
type Git struct {
	Known bool
	// Branch is the branch checked out, or empty on a detached HEAD.
	Branch string
	// Detached is true when no branch is checked out.
	Detached bool
	// Commit is HEAD's short commit, on a detached HEAD.
	Commit string
	// Tag is a tag pointing at HEAD, on a detached HEAD, or empty when none
	// does or it was not read in time.
	Tag string
	// Dirty says whether the working tree has uncommitted changes.
	Dirty Dirtiness
	// Upstream is true when the branch tracks one, and git status answered
	// in time; Ahead and Behind are then its commits not on upstream, and
	// upstream's not in it, as of the last fetch.
	Upstream      bool
	Ahead, Behind int
}

// Dirtiness is whether the working tree has uncommitted changes.
type Dirtiness int

// DirtyUnknown means git status did not answer in time, or failed: unknown is
// shown as unknown, never as clean.
const (
	DirtyUnknown Dirtiness = iota
	Clean
	Dirty
)

// ReadGit reads the repository at dir. The branch comes from HEAD, a file read
// that is never late; whether the tree is dirty, and a detached HEAD's tag,
// need git, and are left unknown when ctx ends first. No network: git status
// and git tag are local.
func ReadGit(ctx context.Context, dir string) Git {
	g := ReadHead(dir)
	if !g.Known {
		return g
	}
	var wg sync.WaitGroup
	wg.Go(func() { g.Dirty, g.Upstream, g.Ahead, g.Behind = status(ctx, dir) })
	if g.Detached {
		wg.Go(func() { g.Tag = tagAt(ctx, dir) })
	}
	wg.Wait()
	return g
}

// ReadHead is what the repository at dir has checked out, read from HEAD
// alone, a file read that is never late: whether the tree is dirty is
// unknown. Known is false outside a repository.
func ReadHead(dir string) Git {
	if dir == "" {
		return Git{}
	}
	gitDir, ok := findGitDir(dir)
	if !ok {
		return Git{}
	}
	head, err := os.ReadFile(filepath.Clean(filepath.Join(gitDir, "HEAD")))
	if err != nil {
		return Git{}
	}
	g := Git{Known: true, Dirty: DirtyUnknown}
	ref := strings.TrimSpace(string(head))
	if name, ok := strings.CutPrefix(ref, "ref: "); ok {
		g.Branch = strings.TrimPrefix(name, "refs/heads/")
	} else {
		g.Detached = true
		g.Commit = ref[:min(7, len(ref))]
	}
	return g
}

// findGitDir walks up from dir to the repository's git directory: a .git
// folder, or a .git file naming one, as in a worktree.
func findGitDir(dir string) (string, bool) {
	for d := filepath.Clean(dir); ; d = filepath.Dir(d) {
		dotGit := filepath.Join(d, ".git")
		info, err := os.Stat(dotGit)
		switch {
		case err == nil && info.IsDir():
			return dotGit, true
		case err == nil:
			data, err := os.ReadFile(filepath.Clean(dotGit))
			if err != nil {
				return "", false
			}
			target, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
			if !ok {
				return "", false
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(d, target)
			}
			return target, true
		}
		if parent := filepath.Dir(d); parent == d {
			return "", false
		}
	}
}

// status runs git status once, for whether the tree is dirty and how far
// the branch is from its upstream: --branch adds "# branch.ab +2 -1" when
// it has one. --no-optional-locks keeps it from taking the index lock, so it
// never gets in the way of the session's own git. No network: the counts
// are as of the last fetch.
func status(ctx context.Context, dir string) (d Dirtiness, upstream bool, ahead, behind int) {
	out, err := git(ctx, dir, "--no-optional-locks", "status", "--porcelain=v2", "--branch")
	if err != nil {
		return DirtyUnknown, false, 0, 0
	}
	d = Clean
	for line := range strings.Lines(string(out)) {
		line = strings.TrimRight(line, "\n")
		if ab, ok := strings.CutPrefix(line, "# branch.ab "); ok {
			a, b, found := strings.Cut(ab, " ")
			na, errA := strconv.Atoi(strings.TrimPrefix(a, "+"))
			nb, errB := strconv.Atoi(strings.TrimPrefix(b, "-"))
			if found && errA == nil && errB == nil {
				upstream, ahead, behind = true, na, nb
			}
			continue
		}
		if line != "" && !strings.HasPrefix(line, "#") {
			d = Dirty
		}
	}
	return d, upstream, ahead, behind
}

// tagAt is the newest tag pointing at HEAD, or empty.
func tagAt(ctx context.Context, dir string) string {
	out, err := git(ctx, dir, "tag", "--points-at", "HEAD", "--sort=-version:refname")
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return first
}

// errNoGit means git is not installed.
var errNoGit = errors.New("git is not installed")

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		return nil, errNoGit
	}
	cmd := exec.CommandContext(ctx, path, append([]string{"-C", dir}, args...)...) //nolint:gosec // git, from PATH, with fixed arguments
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	// Once git is stopped, stop waiting for its output too: a git that
	// hands off to a child, as a wrapper does, can leave the output open.
	cmd.WaitDelay = time.Millisecond
	return cmd.Output()
}
