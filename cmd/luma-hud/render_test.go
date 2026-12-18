package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixedNow is the clock every fixture's reset times are written against.
func fixedNow() time.Time { return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) }

// renderFixture runs luma-hud render on one fixture, as the harness would.
func renderFixture(t *testing.T, name string, noColor bool) string {
	t.Helper()
	return renderFixtureWith(t, name, noColor, nil)
}

// renderFixtureWith is renderFixture with more environment variables.
func renderFixtureWith(t *testing.T, name string, noColor bool, vars map[string]string) string {
	t.Helper()
	in, err := fs.ReadFile(os.DirFS(filepath.Join("..", "..", "testdata", "claudecode")), name+".json")
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	state := t.TempDir()
	code := run([]string{"render"}, env{
		stdin:  bytes.NewReader(in),
		stdout: &out,
		stderr: &errOut,
		getenv: func(k string) string {
			switch k {
			case "NO_COLOR":
				if noColor {
					return "1"
				}
			case "XDG_STATE_HOME":
				return state
			}
			return vars[k]
		},
		now: fixedNow,
	})
	if code != exitOK {
		t.Fatalf("render exited %d: %s", code, errOut.String())
	}
	return strings.TrimSuffix(out.String(), "\n")
}

// TestSlimCoreVariants checks each variant of the accepted slim.core mockup
// (docs/design/views/slim.core/mockup.md), as ADR-0011 asks.
func TestSlimCoreVariants(t *testing.T) {
	t.Parallel()
	tests := []struct {
		fixture string
		want    string
	}{
		{"standard", "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37%"},
		{"past-best-over-pace", "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 61%"},
		{"compaction-close-a-little-over-pace", "Opus 4.5 (high) ▓▓▓▓▓▓▓░ 93% | 5h 52%"},
		{"api-key", "Opus 4.5 (high) ▓▓▓░░░░░ 42% | $1.84"},
		{"api-key-cost-unknown", "Opus 4.5 (high) ▓▓▓░░░░░ 42%"},
		{"effort-unknown", "Opus 4.5 ▓▓▓░░░░░ 42% | 5h 37%"},
		{"longest", "Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ 100% | 5h 100%"},
		{"nothing-readable", "[Error] run: luma-hud doctor"},
		// A subscriber's five-hour window vanishes for a moment at its reset:
		// the seven-day window still marks a subscription, so no cost.
		{"five-hour-just-reset", "Opus 4.5 (high) ▓▓▓░░░░░ 42%"},
		// Before the first response context used is unknown and there are no
		// usage windows yet; $0.00 shows nothing.
		{"session-start", "Opus 4.5 (high) ░░░░░░░░ --%"},
		{"sonnet-past-best-sooner", "Sonnet 5.5 (high) ░░░░░░░░ 12% | 5h 37%"},
		{"one-million-window", "Opus 5.5 (high) ▓░░░░░░░ 15% | 5h 37%"},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			if got := renderFixture(t, tt.fixture, true); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestSlimMinimalVariants checks each variant of the accepted slim.minimal
// mockup (docs/design/views/slim.minimal/mockup.md), chosen with
// slim.default: the five-hour window joins only when warn or critical.
func TestSlimMinimalVariants(t *testing.T) {
	t.Parallel()
	minimal := `slim.default = "slim.minimal"` + "\n"
	tests := []struct {
		fixture string
		want    string
	}{
		{"standard", "Opus 4.5 (high) ▓▓▓░░░░░ 42%"},
		{"compaction-close-a-little-over-pace", "Opus 4.5 (high) ▓▓▓▓▓▓▓░ 93% | 5h 52%"},
		{"past-best-over-pace", "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 61%"},
		{"effort-unknown", "Opus 4.5 ▓▓▓░░░░░ 42%"},
		{"session-start", "Opus 4.5 (high) ░░░░░░░░ --%"},
		{"nothing-readable", "[Error] run: luma-hud doctor"},
		{"longest", "Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ 100% | 5h 100%"},
		{"api-key", "Opus 4.5 (high) ▓▓▓░░░░░ 42%"},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			if got := renderFixtureWith(t, tt.fixture, true, withSettings(t, minimal)); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestDisabled checks a segment or segment part turned off with
// disabled = true never shows (S2).
func TestDisabled(t *testing.T) {
	t.Parallel()
	tests := []struct {
		settings string
		want     string
	}{
		{"[model.effort]\ndisabled = true\n", "Opus 4.5 ▓▓▓░░░░░ 42% | 5h 37%"},
		{"[context.gauge]\ndisabled = true\n", "Opus 4.5 (high) 42% | 5h 37%"},
		{"[five_hour]\ndisabled = true\n", "Opus 4.5 (high) ▓▓▓░░░░░ 42%"},
	}
	for _, tt := range tests {
		if got := renderFixtureWith(t, "standard", true, withSettings(t, tt.settings)); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.settings, got, tt.want)
		}
	}
}

// TestSchemeNone checks style.scheme = "none" draws no color at all.
func TestSchemeNone(t *testing.T) {
	t.Parallel()
	got := renderFixtureWith(t, "past-best-over-pace", false, withSettings(t, "[style]\nscheme = \"none\"\n"))
	if want := "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 61%"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestBadSettingsKeepTheLine checks a broken settings file never costs the
// line: the defaults draw it (S7).
func TestBadSettingsKeepTheLine(t *testing.T) {
	t.Parallel()
	got := renderFixtureWith(t, "standard", true, withSettings(t, "[branch\ncap = 3\n"))
	if want := "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37%"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestSlimCoreStyles checks the style rules: which segment parts take which
// style class in each variant.
func TestSlimCoreStyles(t *testing.T) {
	t.Parallel()
	const (
		amber = "\x1b[38;2;245;195;68m"
		red   = "\x1b[31m"
		dim   = "\x1b[2m"
		reset = "\x1b[0m"
	)
	tests := []struct {
		fixture string
		want    string
	}{
		{"standard", "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37%"},
		{"past-best-over-pace", "Opus 4.5 (high) ▓▓▓░░░░░ " + amber + "42%" + reset + " | 5h " + red + "61%" + reset},
		{"compaction-close-a-little-over-pace", "Opus 4.5 (high) ▓▓▓▓▓▓▓░ " + red + "93%" + reset + " | 5h " + amber + "52%" + reset},
		{"longest", "Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ " + red + "100%" + reset + " | 5h " + red + "100%" + reset},
		{"nothing-readable", red + "[Error]" + reset + " run: luma-hud doctor"},
		{"session-start", "Opus 4.5 (high) " + dim + "░░░░░░░░" + reset + " " + dim + "--%" + reset},
		{"sonnet-past-best-sooner", "Sonnet 5.5 (high) ░░░░░░░░ " + amber + "12%" + reset + " | 5h 37%"},
		{"one-million-window", "Opus 5.5 (high) ▓░░░░░░░ " + amber + "15%" + reset + " | 5h 37%"},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			t.Parallel()
			if got := renderFixture(t, tt.fixture, false); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// withSettings writes a settings file and returns the environment that points
// Luma HUD at it.
func withSettings(t *testing.T, toml string) map[string]string {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "luma", "luma-hud", "config.toml")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"XDG_CONFIG_HOME": dir}
}

// TestStyleReachSegment checks style.reach = "segment" colors the whole
// segment: the gauge with its percent, the label with its percent.
func TestStyleReachSegment(t *testing.T) {
	t.Parallel()
	const (
		amber = "\x1b[38;2;245;195;68m"
		red   = "\x1b[31m"
		reset = "\x1b[0m"
	)
	want := "Opus 4.5 (high) " + amber + "▓▓▓░░░░░" + reset + " " + amber + "42%" + reset +
		" | " + red + "5h" + reset + " " + red + "61%" + reset
	got := renderFixtureWith(t, "past-best-over-pace", false, withSettings(t, "[style]\nreach = \"segment\"\n"))
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestRenderReadsTheSessionsRepository runs render as Claude Code would, with
// workspace.current_dir in a repository with uncommitted changes.
func TestRenderReadsTheSessionsRepository(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "feature/LUMA-42-branch"}, {"commit", "-q", "--allow-empty", "-m", "first"}} {
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...) //nolint:gosec // git with a test's own arguments
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "new"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap := strings.Replace(fixture(t, "standard"), `"session_id": "fixture",`, `"session_id": "fixture", "workspace": {"current_dir": "`+dir+`"},`, 1)
	s := newSandbox(t, true)
	if out, _ := s.runAt(fixedNow(), snap, "render"); out != "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | feature/LUMA-42-branch*\n" {
		t.Errorf("got %q", out)
	}
	// Turned off, branch never shows, and Git is never run.
	s.write(filepath.Join(s.home, ".config", "luma", "luma-hud", "config.toml"), "[branch]\ndisabled = true\n")
	if out, _ := s.runAt(fixedNow(), snap, "render"); out != "Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37%\n" {
		t.Errorf("with branch.disabled, got %q", out)
	}
}
