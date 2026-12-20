package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/harness/claudecode"
)

// A session's own file starts with what it is and whose it is, as comments,
// so they never meet a setting's key (agent-interface/plan.md, choice 1).
const (
	projectLine    = "# project: "
	transcriptLine = "# transcript: "
)

// sessionOf is what render's last update says about a session: the folder
// it started in and its transcript; empty when there is no last update.
func sessionOf(e env, id string) (project, transcript string) {
	file, ok := lastUpdateFile(e, id)
	if !ok {
		return "", ""
	}
	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return "", ""
	}
	var u lastUpdate
	if json.Unmarshal(data, &u) != nil {
		return "", ""
	}
	snap, err := claudecode.Parse(bytes.NewReader(u.Input))
	if err != nil {
		return "", ""
	}
	return snap.ProjectDir, snap.Transcript
}

// freshSession is a session's own file with no settings yet: what it is,
// and its project and transcript when render has seen the session.
func freshSession(e env, id string) string {
	var b strings.Builder
	b.WriteString("# This session's own settings, made with luma-hud set --session. They are\n" +
		"# used over config.toml until config.toml changes, then set aside.\n")
	project, transcript := sessionOf(e, id)
	if project != "" {
		b.WriteString(projectLine + project + "\n")
	}
	if transcript != "" {
		b.WriteString(transcriptLine + transcript + "\n")
	}
	return b.String()
}

// sessionTarget is the file a --session change goes to, and its text: the
// session's own file while it is used, else a fresh one, since changes set
// aside by a later everywhere change never come back (choice 2).
func sessionTarget(e env, w io.Writer, id string) (path, text string, err error) {
	if !config.ValidSessionID(id) {
		_, _ = fmt.Fprintf(w, "%q is not a session id\n  Claude Code gives one to each session, such as 4f2a91c0-…\n", id)
		return "", "", exitError(exitCouldNt)
	}
	path, err = config.SessionFile(e.getenv, id)
	if err != nil {
		return "", "", err
	}
	everywhere, err := config.File(e.getenv)
	if err != nil {
		return "", "", err
	}
	if !config.SessionApplies(everywhere, path) {
		return path, freshSession(e, id), nil
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return "", "", fmt.Errorf("reading %s: %w", path, err)
	}
	return path, string(data), nil
}

// sessionLine reads a line written at the top of a session's own file.
func sessionLine(file, prefix string) string {
	f, err := os.Open(filepath.Clean(file))
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() && strings.HasPrefix(sc.Text(), "#") {
		if v, ok := strings.CutPrefix(sc.Text(), prefix); ok {
			return v
		}
	}
	return ""
}

// sweepSessions removes the files of sessions that are over: once the
// session's transcript is gone, since it can never be resumed; or, where
// the harness gave no transcript, after session.keep_for (choice 3). Only
// commands a person runs call it, never render. Best effort.
func sweepSessions(e env) {
	keepFor := config.Resolve(e.getenv).Settings.SessionKeepFor
	own := map[string]string{} // session id: its own file
	if dir, err := config.StateDir(e.getenv); err == nil {
		for _, f := range sessionFiles(filepath.Join(dir, "sessions", config.Harness), ".toml") {
			own[strings.TrimSuffix(filepath.Base(f), ".toml")] = f
		}
	}
	updates := map[string]string{} // session id: its last update
	if dir, err := config.CacheDir(e.getenv); err == nil {
		for _, f := range sessionFiles(filepath.Join(dir, "sessions", config.Harness), ".json") {
			updates[strings.TrimSuffix(filepath.Base(f), ".json")] = f
		}
	}
	over := func(id, file string) bool {
		transcript := sessionLine(own[id], transcriptLine)
		if transcript == "" {
			_, transcript = sessionOf(e, id)
		}
		if transcript != "" {
			_, err := os.Stat(transcript)
			return errors.Is(err, fs.ErrNotExist)
		}
		info, err := os.Stat(file)
		return err == nil && e.now().Sub(info.ModTime()) > keepFor
	}
	for id, f := range own {
		if over(id, f) {
			_ = os.Remove(f)
		}
	}
	for id, f := range updates {
		if over(id, f) {
			_ = os.Remove(f)
		}
	}
}

// sessionFiles are the files with ext in dir; none when it is missing.
func sessionFiles(dir, ext string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ext) && config.ValidSessionID(strings.TrimSuffix(entry.Name(), ext)) {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	return files
}
