package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

// TestVariants checks the composite from each fixture, end to end: the
// segment groups' designs (docs/design/segment-groups/), with the default
// settings, at 80 columns.
func TestVariants(t *testing.T) {
	t.Parallel()
	tests := []struct {
		fixture string
		want    string
	}{
		{"standard", "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%"},
		{"past-best-over-pace", "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 61%"},
		{"compaction-close-a-little-over-pace", "Opus 4.5 (high) ▓▓▓▓▓▓▓░ 372K/400K | 5h 52%"},
		{"api-key", "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | $1.84"},
		{"api-key-cost-unknown", "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K"},
		{"effort-unknown", "Opus 4.5 ▓▓▓░░░░░ 84K/200K | 5h 37%"},
		{"longest", "Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ 200K/200K | 5h 100%"},
		{"nothing-readable", "[Error] run: luma-hud doctor"},
		// A subscriber's five-hour window vanishes for a moment at its reset:
		// the seven-day window still marks a subscription, so no cost, and,
		// calm, it hides.
		{"five-hour-just-reset", "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K"},
		// Before the first response context used is unknown: an empty gauge
		// and blank space where the numbers come; $0.00 shows nothing.
		{"session-start", "Opus 4.5 (high) ░░░░░░░░         "},
		{"sonnet-past-best-sooner", "Sonnet 5.5 (high) ░░░░░░░░ 48K/400K | 5h 37%"},
		{"one-million-window", "Opus 5.5 (high) ▓░░░░░░░ 150K/1.0M | 5h 37%"},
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

// TestSettingsReachTheLine checks a segment's settings in config.toml
// change the line: never, auto, color_when, and a facet off.
func TestSettingsReachTheLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		settings string
		want     string
	}{
		{"[model.effort]\nshow = \"never\"\n", "Opus 4.5 ▓▓▓░░░░░ 168K/400K | 5h 61%"},
		{"[context.gauge]\nshow = \"never\"\n", "Opus 4.5 (high) 168K/400K | 5h 61%"},
		{"[context.percent]\nshow = \"always\"\n", "Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 61%"},
		{"[context.window]\nshow = \"never\"\n", "Opus 4.5 (high) ▓▓▓░░░░░ 168K | 5h 61%"},
		{"[usage]\ndisabled = true\n", "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K"},
		{"[usage.five_hour]\nshow = \"auto\"\nshow_when = [\"before_reset\"]\n", "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K"},
		{"[context]\ndisabled = true\n", "Opus 4.5 (high) | 5h 61%"},
		{"[layout.separator]\ndefault = \"│\"\n", "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K │ 5h 61%"},
	}
	for _, tt := range tests {
		if got := renderFixtureWith(t, "past-best-over-pace", true, withSettings(t, tt.settings)); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.settings, got, tt.want)
		}
	}
}

// TestSchemeNone checks style.scheme = "none" draws no color at all.
func TestSchemeNone(t *testing.T) {
	t.Parallel()
	got := renderFixtureWith(t, "past-best-over-pace", false, withSettings(t, "[style]\nscheme = \"none\"\n"))
	if want := "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 61%"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestBadSettingsKeepTheLine checks a broken settings file never costs the
// line: the defaults draw it (S7).
func TestBadSettingsKeepTheLine(t *testing.T) {
	t.Parallel()
	got := renderFixtureWith(t, "past-best-over-pace", true, withSettings(t, "[git\nmax_length = 3\n"))
	if want := "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 61%"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestStyles checks which segments take which style class from each
// fixture, end to end.
func TestStyles(t *testing.T) {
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
		{"standard", "Opus 4.5 (high) ▓▓▓░░░░░ " + amber + "84K" + reset + "/200K | 5h 37%"},
		{"past-best-over-pace", "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h " + red + "61%" + reset},
		{"compaction-close-a-little-over-pace", "Opus 4.5 (high) ▓▓▓▓▓▓▓░ " + red + "372K" + reset + "/400K | 5h " + amber + "52%" + reset},
		{"longest", "Sonnet 4.5 (medium) ▓▓▓▓▓▓▓▓ " + red + "200K" + reset + "/200K | 5h " + red + "100%" + reset},
		{"nothing-readable", red + "[Error]" + reset + " run: luma-hud doctor"},
		{"session-start", "Opus 4.5 (high) " + dim + "░░░░░░░░" + reset + "         "},
		{"one-million-window", "Opus 5.5 (high) ▓░░░░░░░ 150K/1.0M | 5h 37%"},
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

// TestFitsTheTerminal checks render fits the line to COLUMNS, and to two
// lines when the preferred line max allows.
func TestFitsTheTerminal(t *testing.T) {
	t.Parallel()
	got := renderFixtureWith(t, "past-best-over-pace", true, map[string]string{"COLUMNS": "40"})
	if want := "Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K\n5h 61%"; got != want {
		t.Errorf("40 columns: got %q, want %q", got, want)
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
	// git status may miss render's 40 ms deadline on a busy machine, which
	// draws ? as designed; what this checks is that render reads the
	// session's repository, so it tries a few times, git warmer each time.
	want := "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37% | feature/LUMA-42-branch*\n"
	var out string
	for range 5 {
		if out, _ = s.runAt(fixedNow(), snap, "render"); out == want {
			break
		}
	}
	if out != want {
		t.Errorf("got %q", out)
	}
	// Turned off, Git never shows, and is never run.
	s.write(filepath.Join(s.home, ".config", "luma", "luma-hud", "config.toml"), "[git]\ndisabled = true\n")
	if out, _ := s.runAt(fixedNow(), snap, "render"); out != "Opus 4.5 (high) ▓▓▓░░░░░ 84K/200K | 5h 37%\n" {
		t.Errorf("with git.disabled, got %q", out)
	}
}

func TestDumbTerminalHasNoColor(t *testing.T) {
	t.Parallel()
	got := renderFixtureWith(t, "past-best-over-pace", false, map[string]string{"TERM": "dumb"})
	if strings.Contains(got, "\x1b") {
		t.Errorf("TERM=dumb drew color: %q", got)
	}
}

// TestTooNarrowKeepsEverything checks a segment group that fits nowhere is
// printed whole, never hidden (R40): the model is required, and shows
// however narrow the terminal.
func TestTooNarrowKeepsEverything(t *testing.T) {
	t.Parallel()
	for _, columns := range []string{"6", "12", "20"} {
		got := renderFixtureWith(t, "past-best-over-pace", true, map[string]string{"COLUMNS": columns})
		for _, part := range []string{"Opus 4.5 (high)", "168K/400K", "5h 61%"} {
			if !strings.Contains(got, part) {
				t.Errorf("COLUMNS=%s: %q lost from %q", columns, part, got)
			}
		}
	}
}

// TestReleaseCheckLine checks the line the release check expects, in
// .github/workflows/release-check.yml, is the one render draws, so a
// change to the default line fails here and not after a release.
func TestReleaseCheckLine(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "release-check.yml"))
	if err != nil {
		t.Fatal(err)
	}
	input := regexp.MustCompile(`echo '([^']+)' \| NO_COLOR=1 luma-hud render`).FindAllStringSubmatch(string(data), -1)
	want := regexp.MustCompile(`test "\$line" = "([^"]*)"`).FindAllStringSubmatch(string(data), -1)
	if len(input) == 0 || len(input) != len(want) {
		t.Fatalf("found %d inputs and %d expected lines", len(input), len(want))
	}
	for i := range input {
		dirs := map[string]string{"XDG_STATE_HOME": t.TempDir(), "XDG_CONFIG_HOME": t.TempDir(), "XDG_CACHE_HOME": t.TempDir(), "NO_COLOR": "1"}
		draw := func(args ...string) (string, int) {
			var out bytes.Buffer
			code := run(args, env{
				stdin:  strings.NewReader(input[i][1]),
				stdout: &out,
				stderr: &bytes.Buffer{},
				getenv: func(k string) string { return dirs[k] },
				now:    fixedNow,
			})
			return strings.TrimSuffix(out.String(), "\n"), code
		}
		if got, code := draw("render"); code != exitOK || got != want[i][1] {
			t.Errorf("release-check.yml expects %q; render draws %q", want[i][1], got)
		}
		if strings.Contains(string(data), "luma-hud print --session release-check") {
			if got, code := draw("print", "--session", "release-check"); code != exitOK || got != want[i][1] {
				t.Errorf("release-check.yml expects print to draw %q; it draws %q", want[i][1], got)
			}
		}
	}
}
