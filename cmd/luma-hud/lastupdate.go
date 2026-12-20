package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/config"
)

// lastUpdate is a session's latest update as render drew it, kept in the
// cache folder for print (ADR-0021; agent-interface/plan.md, choices 3 and
// 4). It is cache: deleting it loses no decision, and the next update
// writes it again.
type lastUpdate struct {
	// Input is what the harness sent, as it sent it.
	Input json.RawMessage `json:"input"`
	// Columns is the terminal's width it was drawn at.
	Columns int `json:"columns"`
	// AutoCompactWindow is CLAUDE_CODE_AUTO_COMPACT_WINDOW as render read
	// it, in tokens; zero when unset.
	AutoCompactWindow int `json:"auto_compact_window,omitempty"`
	// Now and Git are what render looked up, so print --frozen draws the
	// same; zero when not needed.
	Now time.Time    `json:"now,omitzero"`
	Git *collect.Git `json:"git,omitempty"`
}

// lastUpdateFile is where a session's last update is kept.
func lastUpdateFile(e env, id string) (string, bool) {
	if !config.ValidSessionID(id) {
		return "", false
	}
	dir, err := config.CacheDir(e.getenv)
	if err != nil {
		return "", false
	}
	return filepath.Join(dir, "sessions", config.Harness, id+".json"), true
}

// keepLastUpdate writes a session's last update, only when it changed.
// Best effort: the line comes first, so trouble writing it costs nothing.
func keepLastUpdate(e env, id string, u lastUpdate) {
	file, ok := lastUpdateFile(e, id)
	if !ok {
		return
	}
	if json.Valid(u.Input) {
		var compact bytes.Buffer
		if json.Compact(&compact, u.Input) == nil {
			u.Input = compact.Bytes()
		}
	} else {
		return
	}
	data, err := json.Marshal(u)
	if err != nil {
		return
	}
	if old, err := os.ReadFile(filepath.Clean(file)); err == nil && bytes.Equal(old, data) {
		return
	}
	_ = writeAtomic(file, data)
}

// writeAtomic writes a file whole or not at all, so a reader never sees half
// of it: a temporary file beside it, renamed over it.
func writeAtomic(file string, data []byte) error {
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), file)
}
