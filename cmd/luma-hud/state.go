package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/config"
)

// stateFile holds what hand-run commands must remember, in the state
// directory (ADR-0008). It is state, not cache: deleting it loses the status
// lines install replaced and when debug mode ends. Only commands a person runs
// write it, one at a time; render only reads it.
const stateFile = "state.json"

// legacyInstallFile is where install kept its state before state.json. It is
// read once and folded in.
const legacyInstallFile = "install.json"

// state is state.json's contents.
type state struct {
	Install installState `json:"install,omitzero"`
	Debug   debugState   `json:"debug,omitzero"`
}

// installState is what install must remember.
type installState struct {
	// ReplacedStatusLines are the status lines install replaced, by the
	// settings file they were in, for uninstall to restore.
	ReplacedStatusLines map[string]json.RawMessage `json:"replaced_status_lines,omitempty"`
	// Skills are the skill folders install wrote, for uninstall to remove.
	Skills []string `json:"skills,omitempty"`
	// AllowRules are the settings files install added the allow rule to,
	// for uninstall to take out again; a rule a person added stays.
	AllowRules []string `json:"allow_rules,omitempty"`
}

// debugState is when debug mode ends. Off is an until in the past; never set
// is the zero value.
type debugState struct {
	// Until is when debug mode ends, in UTC.
	Until time.Time `json:"until,omitzero"`
	// UntilOff is true when debug mode runs until it is turned off.
	UntilOff bool `json:"until_off,omitempty"`
}

// on reports whether debug mode is on at now.
func (d debugState) on(now time.Time) bool {
	return d.UntilOff || now.Before(d.Until)
}

// readState reads state.json, or install.json from before it, or nothing.
func readState(e env) (state, string, error) {
	dir, err := config.StateDir(e.getenv)
	if err != nil {
		return state{}, "", err
	}
	file := filepath.Join(dir, stateFile)
	var s state
	data, err := os.ReadFile(filepath.Clean(file))
	if errors.Is(err, fs.ErrNotExist) {
		legacy, lerr := os.ReadFile(filepath.Clean(filepath.Join(dir, legacyInstallFile)))
		if errors.Is(lerr, fs.ErrNotExist) {
			return s, file, nil
		}
		if lerr != nil {
			return state{}, "", lerr
		}
		if err := json.Unmarshal(legacy, &s.Install); err != nil {
			return state{}, "", fmt.Errorf("reading %s: %w", legacyInstallFile, err)
		}
		return s, file, nil
	}
	if err != nil {
		return state{}, "", err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return state{}, "", fmt.Errorf("reading %s: %w", file, err)
	}
	return s, file, nil
}

// writeState writes state.json whole, through a temporary file renamed into
// place so a crash never leaves it half-written, and removes it when there is
// nothing to remember. Either way install.json, if any, has been folded in and
// goes.
func writeState(file string, s state) error {
	dir := filepath.Dir(file)
	if len(s.Install.ReplacedStatusLines) == 0 && len(s.Install.Skills) == 0 && len(s.Install.AllowRules) == 0 && s.Debug == (debugState{}) {
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return removeLegacy(dir)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, stateFile+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		return err
	}
	return removeLegacy(dir)
}

func removeLegacy(dir string) error {
	err := os.Remove(filepath.Join(dir, legacyInstallFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
