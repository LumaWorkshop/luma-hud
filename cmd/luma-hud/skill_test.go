package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// skillDir is the skill's folder (agent-interface/plan.md, slice 6).
func skillDir() string { return filepath.Join("..", "..", "skills", "hud") }

func readSkill(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(filepath.Join(skillDir(), name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// isCommand is luma-hud then a command word: not a status line that starts
// with a project folder called luma-hud, nor a placeholder.
func isCommand(s string) bool { return regexp.MustCompile(`^luma-hud [a-z]+( |$)`).MatchString(s) }

// skillCommands are the luma-hud commands a skill file names: inline in
// backticks, and on lines of their own in code blocks, which run.
func skillCommands(text string) (inline, blocks []string) {
	for _, m := range regexp.MustCompile("`(?:! )?(luma-hud [^`]+)`").FindAllStringSubmatch(text, -1) {
		if isCommand(m[1]) {
			inline = append(inline, m[1])
		}
	}
	in := false
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(line, "```") {
			in = !in
			continue
		}
		// A command for the person to type with ! runs the same.
		line = strings.TrimPrefix(line, "! ")
		if in && isCommand(line) {
			blocks = append(blocks, line)
		}
	}
	return inline, blocks
}

// TestSkillCommandsExist checks every command and flag the skill names is
// one luma-hud has, so a renamed command or a dropped flag fails here, not
// in a person's conversation (choice 9).
func TestSkillCommandsExist(t *testing.T) {
	t.Parallel()
	root := newRootCommand(env{})
	for _, file := range []string{"SKILL.md", "style.md", "examples.md"} {
		inline, blocks := skillCommands(readSkill(t, file))
		for _, line := range append(inline, blocks...) {
			words := strings.Fields(strings.TrimPrefix(line, "luma-hud "))
			var path []string
			for _, w := range words {
				if strings.HasPrefix(w, "-") || strings.ContainsAny(w, ".=<…$") {
					break
				}
				path = append(path, w)
			}
			c, _, err := root.Find(path)
			if err != nil || c == root {
				t.Errorf("%s: no command %q in %q", file, strings.Join(path, " "), line)
				continue
			}
			for _, w := range words {
				name, ok := strings.CutPrefix(w, "--")
				if !ok {
					continue
				}
				name, _, _ = strings.Cut(name, "=")
				if c.Flags().Lookup(name) == nil {
					t.Errorf("%s: %s has no flag --%s, in %q", file, c.Name(), name, line)
				}
			}
		}
	}
}

// TestSkillExamplesRun checks each command in the skill's code blocks runs,
// against a fixture's last update, as the skill's session.
func TestSkillExamplesRun(t *testing.T) {
	t.Parallel()
	s := newSandbox(t, true)
	s.fixtureUpdate(s.lastUpdateFile("fixture"), nil)
	for _, file := range []string{"SKILL.md", "style.md", "examples.md"} {
		_, blocks := skillCommands(readSkill(t, file))
		for _, line := range blocks {
			line = strings.ReplaceAll(line, "${CLAUDE_SESSION_ID}", "fixture")
			out, code := s.run(strings.Fields(strings.TrimPrefix(line, "luma-hud "))...)
			if code != exitOK {
				t.Errorf("%s: %q exited %d\n%s", file, line, code, out)
			}
		}
	}
}

// TestSkillFrontMatter checks SKILL.md names the skill hud, says when to
// use it, and lets luma-hud run.
func TestSkillFrontMatter(t *testing.T) {
	t.Parallel()
	text := readSkill(t, "SKILL.md")
	front, _, ok := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	if !strings.HasPrefix(text, "---\n") || !ok {
		t.Fatal("SKILL.md has no front matter")
	}
	for _, want := range []string{"name: hud\n", "description: ", "allowed-tools: Bash(luma-hud *)"} {
		if !strings.Contains(front+"\n", want) {
			t.Errorf("front matter lacks %q", want)
		}
	}
	if !strings.Contains(text, "${CLAUDE_SESSION_ID}") {
		t.Error("SKILL.md never names the session")
	}
}

// TestVocabulary checks every glossary term has a row in the skill's
// vocabulary, and every row a glossary term (AR35).
func TestVocabulary(t *testing.T) {
	t.Parallel()
	glossary, err := os.ReadFile(filepath.Join("..", "..", "docs", "glossary.md"))
	if err != nil {
		t.Fatal(err)
	}
	var terms []string
	for _, m := range regexp.MustCompile(`(?m)^\| \*\*([^*]+)\*\* \|`).FindAllStringSubmatch(string(glossary), -1) {
		terms = append(terms, m[1])
	}
	var rows []string
	for _, m := range regexp.MustCompile(`(?m)^\| ([^|*]+?) \|`).FindAllStringSubmatch(readSkill(t, "vocabulary.md"), -1) {
		if m[1] != "Term" && !strings.HasPrefix(m[1], "---") {
			rows = append(rows, m[1])
		}
	}
	for _, term := range terms {
		if !slices.Contains(rows, term) {
			t.Errorf("vocabulary.md has no row for the glossary's %s", term)
		}
	}
	for _, row := range rows {
		if !slices.Contains(terms, row) {
			t.Errorf("vocabulary.md's %s is not in the glossary", row)
		}
	}
	if len(terms) < 40 {
		t.Errorf("found only %d glossary terms", len(terms))
	}
}
