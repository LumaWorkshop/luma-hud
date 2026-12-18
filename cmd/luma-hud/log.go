package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/config"
)

// The log is kept under logMaxTotal in all (ADR-0008). Each session writes its
// own file, so sessions never share one and need no lock; a file rotates at a
// tenth of the total, and the oldest files go once the folder passes it. The
// total becomes a setting in v0.3.
const (
	logMaxTotal = 100 << 20
	logMaxFile  = logMaxTotal / 10
)

// logDir is the log's folder in the state directory.
func logDir(e env) (string, error) {
	dir, err := config.StateDir(e.getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "log"), nil
}

// appendLog adds one line to a session's log, rotating and pruning as it
// goes. An ordinary call appends and asks the open file its size; pruning
// lists the folder only when a file appears.
func appendLog(e env, session string, line []byte) error {
	dir, err := logDir(e)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	name := logName(session)
	file := filepath.Join(dir, name+".jsonl")
	_, statErr := os.Stat(file)
	created := errors.Is(statErr, fs.ErrNotExist)

	f, err := os.OpenFile(filepath.Clean(file), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		_ = f.Close()
		return err
	}
	info, err := f.Stat()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if info.Size() >= logMaxFile {
		if err := os.Rename(file, filepath.Join(dir, name+"."+strconv.Itoa(nextRotation(dir, name))+".jsonl")); err != nil {
			return err
		}
		created = true
	}
	if created {
		return pruneLog(dir, logMaxTotal)
	}
	return nil
}

// logName makes a session id safe as a file name.
func logName(session string) string {
	clean := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			return r
		}
		return '_'
	}, session)
	if clean == "" {
		return "unknown"
	}
	return clean
}

// nextRotation is the number for a session's next rotated file: one past the
// highest there.
func nextRotation(dir, name string) int {
	entries, _ := os.ReadDir(dir)
	highest := 0
	for _, entry := range entries {
		middle, ok := strings.CutPrefix(entry.Name(), name+".")
		if !ok {
			continue
		}
		middle, ok = strings.CutSuffix(middle, ".jsonl")
		if n, err := strconv.Atoi(middle); ok && err == nil && n > highest {
			highest = n
		}
	}
	return highest + 1
}

// pruneLog removes the oldest log files until the folder is under limit. Two
// sessions pruning at once may remove one file too many, which is harmless.
func pruneLog(dir string, limit int64) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	type logFile struct {
		path string
		info fs.FileInfo
	}
	var files []logFile
	var total int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, logFile{filepath.Join(dir, entry.Name()), info})
		total += info.Size()
	}
	sort.Slice(files, func(i, j int) bool { return files[i].info.ModTime().Before(files[j].info.ModTime()) })
	for _, f := range files {
		if total <= limit {
			break
		}
		if err := os.Remove(f.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		total -= f.info.Size()
	}
	return nil
}
