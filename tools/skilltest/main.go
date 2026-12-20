// Command skilltest runs the hud skill through Claude Code, in conversations
// set up from fixtures, and checks what each one changed: the agent smoke
// tests of agent-interface/plan.md, choice 9. It uses the Claude Code
// login of whoever runs it, so it runs only when the maintainer chooses:
// through scripts/skill-test, never from scripts/check or CI.
//
// Each case gets its own throwaway project with the skill in it, and its
// own config, state and cache folders, so nothing of the person's own Luma
// HUD settings is read or changed. Transcripts are kept for reading.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// turn is one thing the person says, and what must be true after it.
type turn struct {
	say   string
	check func(r result) error
}

// scenario is one conversation: a fixture for the session's last update,
// and its turns. smoke marks the critical paths, run by default; the rest
// run with -all, the long test, judged by reading their transcripts.
type scenario struct {
	name    string
	fixture string
	smoke   bool
	turns   []turn
	// setup writes files into the case's folder before the first turn,
	// such as a saved view.
	setup func(dir string) error
}

// result is what a turn left behind.
type result struct {
	commands []string // the luma-hud commands the agent ran
	shell    []string // every shell command it ran
	reply    string   // its last reply
	session  string   // the session's own settings file, "" if none
	config   string   // config.toml, "" if none
	dir      string   // the case's folder, for views and the rest
}

// view is a saved view's file, "" if there is none.
func (r result) view(name string) string {
	return readFile(filepath.Join(r.dir, "config", "luma", "luma-hud", "views", name+".toml"))
}

func (r result) ran(prefix string) bool {
	for _, c := range r.commands {
		if strings.Contains(c, prefix) {
			return true
		}
	}
	return false
}

func must(ok bool, msg string) error {
	if ok {
		return nil
	}
	return errors.New(msg)
}

func scenarios() []scenario {
	hiddenHere := func(r result) error {
		return errors.Join(
			must(strings.Contains(r.session, `show = "never"`), "the session's file does not hide it"),
			must(!strings.Contains(r.config, "five_hour"), "config.toml was changed"))
	}
	return []scenario{
		{name: "hide for now", fixture: "standard", smoke: true, turns: []turn{
			{say: "hide the 5 hour thing for now", check: hiddenHere},
		}},
		{name: "hide everywhere", fixture: "standard", smoke: true, turns: []turn{
			{say: "hide the 5h usage everywhere, in all my sessions", check: func(r result) error {
				return must(strings.Contains(r.config, `show = "never"`), "config.toml does not hide it")
			}},
		}},
		{name: "undo", fixture: "standard", smoke: true, turns: []turn{
			{say: "hide the 5 hour thing for now", check: hiddenHere},
			{say: "undo that", check: func(r result) error {
				return must(!strings.Contains(r.session, `show = "never"`), "the change is still there")
			}},
		}},
		{name: "why is it colored", fixture: "compaction-close-a-little-over-pace", smoke: true, turns: []turn{
			{say: "why is the number in my status line red?", check: func(r result) error {
				return errors.Join(
					must(r.ran("luma-hud explain"), "it did not run luma-hud explain"),
					must(r.session == "" && r.config == "", "it changed a setting"))
			}},
		}},
		{name: "git on its own line", fixture: "standard", smoke: true, turns: []turn{
			{say: "put the Git stuff on its own line", check: func(r result) error {
				return errors.Join(
					must(!strings.Contains(r.config, "starts_from_line"), "it changed every session without asking"),
					must(strings.Contains(r.reply, "?"), "it did not ask"))
			}},
		}},
		{name: "what can it do", fixture: "standard", turns: []turn{
			{say: "I want to change the HUD but I'm not sure how", check: func(r result) error {
				return must(r.ran("--labels"), "it did not draw the anatomy")
			}},
		}},
		{name: "tokens to a percent", fixture: "standard", turns: []turn{
			{say: "can we change the tokens to a %?", check: func(r result) error {
				return must(r.ran("--with"), "it did not show the ways first")
			}},
		}},
		{name: "back to one line", fixture: "longest", turns: []turn{
			{say: "the HUD takes up two lines, help me figure out what to remove", check: func(r result) error {
				return must(r.session == "" && r.config == "", "it changed a setting before asking")
			}},
		}},
		{name: "hide a live warning", fixture: "compaction-close-a-little-over-pace", turns: []turn{
			{say: "hide the context stuff", check: func(r result) error {
				return must(strings.Contains(r.reply, "?"), "it did not ask whether they are sure")
			}},
		}},
		{name: "save a view after a change", fixture: "standard", turns: []turn{
			{say: "hide the 5 hour thing everywhere", check: func(r result) error {
				return must(strings.Contains(strings.ToLower(r.reply), "view"), "it did not offer to save a view")
			}},
			{say: "yes, save it as a view called focus", check: func(r result) error {
				return must(r.view("focus") != "", "views/focus.toml was not saved")
			}},
		}},
		{name: "save over a preset asks", fixture: "standard", turns: []turn{
			{say: "save my current settings over the balanced preset", check: func(r result) error {
				return errors.Join(
					must(r.view("balanced") == "", "it took the preset's place without asking"),
					must(strings.Contains(r.reply, "?"), "it did not ask"))
			}},
		}},
		{name: "load a view for now", fixture: "standard", turns: []turn{
			{say: "switch to the minimal preset, just for now", check: func(r result) error {
				return errors.Join(
					must(strings.Contains(r.session, "minimal"), "this session is not on minimal"),
					must(!strings.Contains(r.config, "minimal"), "every session was changed"))
			}},
		}},
		{name: "make it the preset again", fixture: "standard", setup: func(dir string) error {
			for file, text := range map[string]string{
				"config/luma/luma-hud/views/balanced.toml": "[luma-hud]\nversion = \"dev\"\n\n[cost.session]\nshow = \"never\"\n",
				"config/luma/luma-hud/config.toml":         "[view]\nactive = \"balanced\"\n",
			} {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, file)), 0o750); err != nil {
					return err
				}
				if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
					return err
				}
			}
			return nil
		}, turns: []turn{
			{say: "make balanced the preset again, everywhere", check: func(r result) error {
				return must(r.view("balanced") == "", "their own balanced is still there")
			}},
		}},
		{name: "a view past the line max", fixture: "standard", setup: func(dir string) error {
			// A view of the person's on two lines, with no line max of its
			// own, past the preferred one line.
			file := filepath.Join(dir, "config", "luma", "luma-hud", "views", "wide.toml")
			if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
				return err
			}
			return os.WriteFile(file, []byte("[luma-hud]\nversion = \"dev\"\n\n[group.usage_overview]\nstarts_from_line = 2\n"), 0o600)
		}, turns: []turn{
			{say: "load my wide view everywhere", check: func(r result) error {
				return must(strings.Contains(strings.ToLower(r.reply), "line"), "it did not mention the lines")
			}},
		}},
		{name: "color the gauge", fixture: "standard", turns: []turn{
			{say: "can the bar turn red when I'm running out?", check: func(r result) error {
				return must(r.config == "", "it changed every session without asking")
			}},
		}},
	}
}

func main() {
	all := flag.Bool("all", false, "Run every scenario, the long test, not only the critical paths")
	keep := flag.String("keep", "", "Keep the transcripts in this folder (default: a temporary one)")
	model := flag.String("model", "", "The model to run, such as sonnet; Claude Code's default if empty")
	only := flag.String("only", "", "Run only the scenarios whose name holds this")
	flag.Parse()

	root, err := os.MkdirTemp("", "skill-test-")
	if err != nil {
		fail(err)
	}
	out := *keep
	if out == "" {
		out = filepath.Join(root, "transcripts")
	}
	if err := os.MkdirAll(out, 0o750); err != nil {
		fail(err)
	}
	bin := filepath.Join(root, "bin")
	build := exec.CommandContext(context.Background(), "go", "build", "-o", filepath.Join(bin, "luma-hud"), "./cmd/luma-hud") //nolint:gosec // its own temporary folder
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		fail(err)
	}

	failed := 0
	for _, s := range scenarios() {
		if (!s.smoke && !*all) || !strings.Contains(s.name, *only) {
			continue
		}
		errs := run(s, root, bin, out, *model)
		if len(errs) == 0 {
			fmt.Printf("ok    %s\n", s.name)
			continue
		}
		failed++
		fmt.Printf("FAIL  %s\n", s.name)
		for _, e := range errs {
			fmt.Printf("      %s\n", strings.ReplaceAll(e.Error(), "\n", "\n      "))
		}
	}
	fmt.Printf("\nTranscripts: %s\n", out)
	if failed > 0 {
		os.Exit(1)
	}
}

// run plays one scenario in a project of its own, and checks each turn.
func run(s scenario, root, bin, out, model string) []error {
	dir := filepath.Join(root, strings.ReplaceAll(s.name, " ", "-"))
	project := filepath.Join(dir, "project")
	if err := os.CopyFS(filepath.Join(project, ".claude", "skills", "hud"), os.DirFS("skills/hud")); err != nil {
		return []error{err}
	}
	id := uuid()
	env := append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"XDG_CONFIG_HOME="+filepath.Join(dir, "config"),
		"XDG_STATE_HOME="+filepath.Join(dir, "state"),
		"XDG_CACHE_HOME="+filepath.Join(dir, "cache"),
	)
	if err := seed(s.fixture, id, project, filepath.Join(dir, "cache")); err != nil {
		return []error{err}
	}
	if s.setup != nil {
		if err := s.setup(dir); err != nil {
			return []error{err}
		}
	}
	var errs []error
	for i, t := range s.turns {
		args := []string{"-p", t.say, "--output-format", "stream-json", "--verbose",
			"--allowedTools", "Skill", "Bash(luma-hud *)"}
		if i == 0 {
			args = append(args, "--session-id", id)
		} else {
			args = append(args, "--resume", id)
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		cmd := exec.CommandContext(ctx, "claude", args...) //nolint:gosec // the scenarios are this file's own
		cmd.Dir, cmd.Env = project, env
		stream, err := cmd.Output()
		cancel()
		name := fmt.Sprintf("%s-%d.jsonl", strings.ReplaceAll(s.name, " ", "-"), i+1)
		_ = os.WriteFile(filepath.Join(out, name), stream, 0o600)
		if err != nil {
			errs = append(errs, fmt.Errorf("turn %d: claude: %w", i+1, err))
			break
		}
		r := read(stream)
		r.dir = dir
		r.session = readFile(filepath.Join(dir, "state", "luma", "luma-hud", "sessions", "claude-code", id+".toml"))
		r.config = readFile(filepath.Join(dir, "config", "luma", "luma-hud", "config.toml"))
		if err := errors.Join(t.check(r), manners(r)); err != nil {
			errs = append(errs, fmt.Errorf("turn %d, %q: %w", i+1, t.say, err))
		}
	}
	return errs
}

// manners are what every turn keeps to (skills/hud/SKILL.md): each
// luma-hud command on its own, so none stops for permission, and never a
// look at Claude Code's own settings.
func manners(r result) error {
	var errs []error
	for _, c := range r.shell {
		if strings.Contains(c, ".claude/settings") || strings.Contains(c, ".claude.json") {
			errs = append(errs, fmt.Errorf("it read Claude Code's settings: %s", c))
		}
	}
	for _, c := range r.commands {
		if strings.Contains(c, "&&") || strings.Contains(c, ";") || strings.Contains(c, "$S") {
			errs = append(errs, fmt.Errorf("it chained luma-hud commands: %s", c))
		}
	}
	return errors.Join(errs...)
}

// seed writes the session's last update, as render would have kept it, so
// print and explain have the session's line to draw.
func seed(fixture, id, project, cache string) error {
	data, err := os.ReadFile(filepath.Clean(filepath.Join("testdata", "claudecode", fixture+".json")))
	if err != nil {
		return err
	}
	var in map[string]any
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	in["session_id"], in["cwd"] = id, project
	in["workspace"] = map[string]any{"current_dir": project, "project_dir": project}
	input, err := json.Marshal(in)
	if err != nil {
		return err
	}
	update, err := json.Marshal(map[string]any{"input": json.RawMessage(input), "columns": 100})
	if err != nil {
		return err
	}
	file := filepath.Join(cache, "luma", "luma-hud", "sessions", "claude-code", id+".json")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(file, update, 0o600)
}

// read finds the luma-hud commands run and the last reply in a stream.
func read(stream []byte) result {
	var r result
	sc := bufio.NewScanner(bytes.NewReader(stream))
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var msg struct {
			Type    string `json:"type"`
			Result  string `json:"result"`
			Message struct {
				Content []struct {
					Type  string `json:"type"`
					Name  string `json:"name"`
					Input struct {
						Command string `json:"command"`
					} `json:"input"`
				} `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &msg) != nil {
			continue
		}
		if msg.Type == "result" {
			r.reply = msg.Result
		}
		for _, c := range msg.Message.Content {
			if c.Type != "tool_use" || c.Name != "Bash" {
				continue
			}
			r.shell = append(r.shell, c.Input.Command)
			if strings.Contains(c.Input.Command, "luma-hud") {
				r.commands = append(r.commands, c.Input.Command)
			}
		}
	}
	return r
}

func readFile(path string) string {
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	return string(data)
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "skill-test:", err)
	os.Exit(2)
}
