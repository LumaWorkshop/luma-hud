package collect_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// repo makes a Git repository with one commit on main, in a folder of its own.
func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", "README")
	gitIn(t, dir, "commit", "-q", "-m", "first")
	return dir
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...) //nolint:gosec // git with a test's own arguments
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func read(dir string) collect.Git {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return collect.ReadGit(ctx, dir)
}

func TestReadGit(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	t.Run("clean branch", func(t *testing.T) {
		t.Parallel()
		g := read(repo(t))
		if !g.Known || g.Branch != "main" || g.Detached || g.Dirty != collect.Clean {
			t.Errorf("%+v", g)
		}
	})

	t.Run("dirty, from a subfolder", func(t *testing.T) {
		t.Parallel()
		dir := repo(t)
		sub := filepath.Join(dir, "sub")
		if err := os.Mkdir(sub, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sub, "new"), []byte("y\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		g := read(sub)
		if !g.Known || g.Branch != "main" || g.Dirty != collect.Dirty {
			t.Errorf("%+v", g)
		}
	})

	t.Run("a branch with a slash", func(t *testing.T) {
		t.Parallel()
		dir := repo(t)
		gitIn(t, dir, "checkout", "-q", "-b", "feature/LUMA-1234-x")
		if g := read(dir); g.Branch != "feature/LUMA-1234-x" {
			t.Errorf("%+v", g)
		}
	})

	t.Run("detached at a tag", func(t *testing.T) {
		t.Parallel()
		dir := repo(t)
		gitIn(t, dir, "tag", "v0.1.5")
		gitIn(t, dir, "checkout", "-q", "--detach")
		g := read(dir)
		if !g.Detached || g.Tag != "v0.1.5" || len(g.Commit) != 7 || g.Branch != "" {
			t.Errorf("%+v", g)
		}
	})

	t.Run("detached, no tag", func(t *testing.T) {
		t.Parallel()
		dir := repo(t)
		gitIn(t, dir, "checkout", "-q", "--detach")
		g := read(dir)
		if !g.Detached || g.Tag != "" || len(g.Commit) != 7 {
			t.Errorf("%+v", g)
		}
	})

	t.Run("a worktree", func(t *testing.T) {
		t.Parallel()
		dir := repo(t)
		wt := filepath.Join(t.TempDir(), "wt")
		gitIn(t, dir, "worktree", "add", "-q", "-b", "agent-a1b2c3", wt)
		if g := read(wt); !g.Known || g.Branch != "agent-a1b2c3" || g.Dirty != collect.Clean {
			t.Errorf("%+v", g)
		}
	})

	t.Run("no upstream", func(t *testing.T) {
		t.Parallel()
		if g := read(repo(t)); g.Upstream || g.Ahead != 0 || g.Behind != 0 {
			t.Errorf("%+v", g)
		}
	})

	t.Run("behind and ahead of upstream", func(t *testing.T) {
		t.Parallel()
		origin := repo(t)
		clone := filepath.Join(t.TempDir(), "clone")
		gitIn(t, origin, "clone", "-q", origin, clone)
		if g := read(clone); !g.Upstream || g.Ahead != 0 || g.Behind != 0 {
			t.Errorf("even: %+v", g)
		}
		gitIn(t, clone, "commit", "-q", "--allow-empty", "-m", "mine")
		gitIn(t, clone, "commit", "-q", "--allow-empty", "-m", "mine too")
		gitIn(t, origin, "commit", "-q", "--allow-empty", "-m", "theirs")
		if g := read(clone); g.Ahead != 2 || g.Behind != 0 {
			t.Errorf("before a fetch: %+v", g)
		}
		gitIn(t, clone, "fetch", "-q")
		if g := read(clone); !g.Upstream || g.Ahead != 2 || g.Behind != 1 || g.Dirty != collect.Clean {
			t.Errorf("after a fetch: %+v", g)
		}
	})

	t.Run("not a repository", func(t *testing.T) {
		t.Parallel()
		if g := read(t.TempDir()); g.Known {
			t.Errorf("%+v", g)
		}
	})
}

// TestGitTooSlow is R8's check: with git replaced by a script that sleeps 5 s,
// the line still renders in time. The branch is read from HEAD, so it stays;
// whether the tree is dirty is unknown. Not parallel: it changes PATH.
func TestGitTooSlow(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := repo(t)
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "git"), []byte("#!/bin/sh\nexec /bin/sleep 5\n"), 0o700); err != nil { //nolint:gosec // an executable stand-in
		t.Fatal(err)
	}
	t.Setenv("PATH", fake)
	start := time.Now()
	v := collect.Gather([]collect.Kind{collect.GitRepo}, collect.Sources{Git: collect.ReadGit, Deadline: 40 * time.Millisecond}, snapshotIn(dir))
	if took := time.Since(start); took < 35*time.Millisecond || took > 200*time.Millisecond {
		t.Errorf("took %v, want about the 40 ms deadline", took)
	}
	if !v.Git.Known || v.Git.Branch != "main" || v.Git.Dirty != collect.DirtyUnknown {
		t.Errorf("%+v", v.Git)
	}
}

func snapshotIn(dir string) snapshot.Snapshot { return snapshot.Snapshot{Dir: dir} }

// TestGitWrapperTooSlow is TestGitTooSlow with a git that hands off to a
// child, as a wrapper does, which keeps the output open after git is
// stopped: the branch still shows, read from HEAD. Not parallel: it changes
// PATH.
func TestGitWrapperTooSlow(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := repo(t)
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "git"), []byte("#!/bin/sh\n/bin/sleep 5 &\nexec /bin/sleep 5\n"), 0o700); err != nil { //nolint:gosec // an executable stand-in
		t.Fatal(err)
	}
	t.Setenv("PATH", fake)
	start := time.Now()
	v := collect.Gather([]collect.Kind{collect.GitRepo}, collect.Sources{Git: collect.ReadGit, Deadline: 40 * time.Millisecond}, snapshotIn(dir))
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Errorf("took %v, want about the 40 ms deadline", took)
	}
	if !v.Git.Known || v.Git.Branch != "main" || v.Git.Dirty != collect.DirtyUnknown {
		t.Errorf("%+v", v.Git)
	}
}
