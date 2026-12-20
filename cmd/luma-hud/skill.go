package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lumaworkshop/luma-hud/internal/harness/claudecode"
	"github.com/lumaworkshop/luma-hud/skills"
)

// allowRule lets the skill run luma-hud in every turn, not only the one
// that loads it (agent-interface/plan.md, choice 15; spike S5).
const allowRule = "Bash(luma-hud *)"

// skillPath is where the hud skill goes for a scope: the person's skills
// folder, or for --project and --local the project's.
func skillPath(e env, scope claudecode.Scope) (string, error) {
	if scope != claudecode.User {
		cwd, err := e.getwd()
		if err != nil {
			return "", err
		}
		return filepath.Join(cwd, ".claude", "skills", "hud"), nil
	}
	settings, err := claudecode.SettingsPath(claudecode.User, e.getenv, "")
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(settings), "skills", "hud"), nil
}

// What a skill folder holds, against the skill built into this luma-hud.
const (
	skillMissing = "missing"
	skillSame    = "same"
	skillDiffers = "differs"
)

// skillState compares a skill folder with the skill built in.
func skillState(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err != nil {
		return skillMissing
	}
	state := skillSame
	_ = fs.WalkDir(skills.Hud(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		want, err := fs.ReadFile(skills.Hud(), name)
		if err != nil {
			return err
		}
		got, err := os.ReadFile(filepath.Clean(filepath.Join(dir, name)))
		if err != nil || !bytes.Equal(got, want) {
			state = skillDiffers
			return fs.SkipAll
		}
		return nil
	})
	return state
}

// writeSkill writes the built-in skill into dir, whole.
func writeSkill(dir string) error {
	return fs.WalkDir(skills.Hud(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, name)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		data, err := fs.ReadFile(skills.Hud(), name)
		if err != nil {
			return err
		}
		return writeAtomic(target, data)
	})
}

// removeSkill removes the files the built-in skill has from dir, then dir
// if nothing else is in it: only what install wrote.
func removeSkill(dir string) error {
	err := fs.WalkDir(skills.Hud(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	_ = os.Remove(dir) // only when empty
	return nil
}
