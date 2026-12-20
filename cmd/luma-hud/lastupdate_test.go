package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// renderInput runs render on input with the cache folder given.
func renderInput(t *testing.T, input, cache string) {
	t.Helper()
	var out, errOut bytes.Buffer
	state := t.TempDir()
	code := run([]string{"render"}, env{
		stdin:  bytes.NewReader([]byte(input)),
		stdout: &out,
		stderr: &errOut,
		getenv: func(k string) string {
			switch k {
			case "XDG_CACHE_HOME":
				return cache
			case "XDG_STATE_HOME":
				return state
			case "COLUMNS":
				return "120"
			}
			return ""
		},
		now: fixedNow,
	})
	if code != exitOK {
		t.Fatalf("render exited %d: %s", code, errOut.String())
	}
}

// TestLastUpdate checks render keeps each session's last update, with what
// the harness sent and the width, and rewrites it only when it changed.
func TestLastUpdate(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	input := `{"session_id": "abc-123", "model": {"id": "claude-opus-4-5", "display_name": "Opus 4.5"}}`
	renderInput(t, input, cache)

	file := filepath.Join(cache, "luma", "luma-hud", "sessions", "claude-code", "abc-123.json")
	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		t.Fatal(err)
	}
	var u lastUpdate
	if err := json.Unmarshal(data, &u); err != nil {
		t.Fatal(err)
	}
	if u.Columns != 120 || !bytes.Contains(u.Input, []byte(`"session_id":"abc-123"`)) {
		t.Errorf("last update = %s", data)
	}

	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
	renderInput(t, input, cache)
	if info, err := os.Stat(file); err != nil || !info.ModTime().Equal(old) {
		t.Errorf("an unchanged update rewrote the file")
	}
}

// TestLastUpdateSessionID checks a session id that could name another
// folder is never written.
func TestLastUpdateSessionID(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	renderInput(t, `{"session_id": "../../escape", "model": {"display_name": "Opus 4.5"}}`, cache)
	var files []string
	_ = filepath.WalkDir(cache, func(path string, d os.DirEntry, _ error) error {
		if d != nil && !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if len(files) != 0 {
		t.Errorf("wrote %q", files)
	}
}
