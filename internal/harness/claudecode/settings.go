package claudecode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Scope is which of Claude Code's settings files an entry goes in.
type Scope int

// The scopes, lowest precedence first: Claude Code reads the local file over
// the project file over the user's.
const (
	User Scope = iota
	Project
	Local
)

// String names a scope as its flag does.
func (s Scope) String() string {
	switch s {
	case Project:
		return "project"
	case Local:
		return "local"
	case User:
		return "user"
	default:
		return "user"
	}
}

// RenderCommand is the status line command for a shared settings file,
// found on each person's PATH (ADR-0016).
const RenderCommand = "luma-hud render"

// notInstalled follows every command install writes: when luma-hud cannot be
// started, the status line says so and where to get it, instead of going
// blank. luma-hud render itself always exits 0, so this runs only when
// luma-hud is missing, and Claude Code's input is still there for it.
const notInstalled = " 2>/dev/null || echo 'luma-hud not installed: github.com/LumaWorkshop/luma-hud'"

// WithFallback is a render command followed by the not-installed fallback.
func WithFallback(command string) string {
	return command + notInstalled
}

// SettingsPath is the settings file for a scope. The user's file honors
// CLAUDE_CONFIG_DIR; the project and local files are in the working
// directory's .claude folder.
func SettingsPath(s Scope, getenv func(string) string, cwd string) (string, error) {
	switch s {
	case Project:
		return filepath.Join(cwd, ".claude", "settings.json"), nil
	case Local:
		return filepath.Join(cwd, ".claude", "settings.local.json"), nil
	case User:
		if dir := getenv("CLAUDE_CONFIG_DIR"); dir != "" {
			return filepath.Join(dir, "settings.json"), nil
		}
		home := getenv("HOME")
		if home == "" {
			return "", errNoHome
		}
		return filepath.Join(home, ".claude", "settings.json"), nil
	default:
		return "", fmt.Errorf("unknown scope %d", s)
	}
}

// errNoHome means HOME is not set.
var errNoHome = errors.New("HOME is not set")

// field is one top-level setting, kept as written.
type field struct {
	key   string
	value json.RawMessage
}

// Settings is a Claude Code settings file, with its top-level settings in
// the order they were written, so editing one leaves the rest as they were.
type Settings struct {
	fields []field
}

// ReadSettings reads a settings file. A missing or empty file is empty
// settings.
func ReadSettings(path string) (Settings, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return Settings{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return Settings{}, fmt.Errorf("%s is not a JSON object", path)
	}
	fields, err := readFields(dec)
	if err != nil {
		return Settings{}, fmt.Errorf("reading %s: %w", path, err)
	}
	return Settings{fields: fields}, nil
}

// readFields reads an object's fields in order, after its opening brace.
func readFields(dec *json.Decoder) ([]field, error) {
	var fields []field
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := tok.(string)
		if !ok {
			return nil, errors.New("a key is not a string")
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		fields = append(fields, field{key: key, value: raw})
	}
	return fields, nil
}

// object reads a JSON object's fields in order; none for an empty value.
func object(raw json.RawMessage) ([]field, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	return readFields(dec)
}

// encode writes fields as a JSON object, in order.
func encode(fields []field) (json.RawMessage, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(f.key)
		if err != nil {
			return nil, err
		}
		b.Write(key)
		b.WriteByte(':')
		b.Write(f.value)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// get is a field's value, or nil.
func get(fields []field, key string) json.RawMessage {
	for _, f := range fields {
		if f.key == key {
			return f.value
		}
	}
	return nil
}

// put sets a field, in place if it exists.
func put(fields []field, key string, v json.RawMessage) []field {
	for i := range fields {
		if fields[i].key == key {
			fields[i].value = v
			return fields
		}
	}
	return append(fields, field{key: key, value: v})
}

// Allows reports whether permissions.allow holds rule.
func (s *Settings) Allows(rule string) bool {
	rules, _, err := s.allowRules()
	return err == nil && slices.Contains(rules, rule)
}

// Allow adds rule to permissions.allow, leaving the rest as written; false
// when it is there already.
func (s *Settings) Allow(rule string) (bool, error) {
	rules, perms, err := s.allowRules()
	if err != nil || slices.Contains(rules, rule) {
		return false, err
	}
	return true, s.setAllow(perms, append(rules, rule))
}

// Disallow removes rule from permissions.allow; false when it was not
// there.
func (s *Settings) Disallow(rule string) (bool, error) {
	rules, perms, err := s.allowRules()
	if err != nil || !slices.Contains(rules, rule) {
		return false, err
	}
	return true, s.setAllow(perms, slices.DeleteFunc(rules, func(r string) bool { return r == rule }))
}

// allowRules are permissions.allow, and the permissions object's fields.
func (s *Settings) allowRules() ([]string, []field, error) {
	perms, err := object(get(s.fields, "permissions"))
	if err != nil {
		return nil, nil, fmt.Errorf("permissions: %w", err)
	}
	var rules []string
	if raw := get(perms, "allow"); raw != nil {
		if err := json.Unmarshal(raw, &rules); err != nil {
			return nil, nil, fmt.Errorf("permissions.allow: %w", err)
		}
	}
	return rules, perms, nil
}

// setAllow writes permissions.allow; with no rules left, it takes out the
// list, and the permissions object when nothing else is in it.
func (s *Settings) setAllow(perms []field, rules []string) error {
	if len(rules) == 0 {
		perms = slices.DeleteFunc(perms, func(f field) bool { return f.key == "allow" })
	} else {
		allow, err := json.Marshal(rules)
		if err != nil {
			return err
		}
		perms = put(perms, "allow", allow)
	}
	if len(perms) == 0 {
		s.fields = slices.DeleteFunc(s.fields, func(f field) bool { return f.key == "permissions" })
		return nil
	}
	obj, err := encode(perms)
	if err != nil {
		return err
	}
	s.fields = put(s.fields, "permissions", obj)
	return nil
}

// StatusLine returns the statusLine entry as written, or nil.
func (s *Settings) StatusLine() json.RawMessage {
	for _, f := range s.fields {
		if f.key == "statusLine" {
			return f.value
		}
	}
	return nil
}

// SetStatusLine sets the statusLine entry, in place if it exists.
func (s *Settings) SetStatusLine(v json.RawMessage) {
	for i := range s.fields {
		if s.fields[i].key == "statusLine" {
			s.fields[i].value = v
			return
		}
	}
	s.fields = append(s.fields, field{key: "statusLine", value: v})
}

// RemoveStatusLine removes the statusLine entry.
func (s *Settings) RemoveStatusLine() {
	kept := s.fields[:0]
	for _, f := range s.fields {
		if f.key != "statusLine" {
			kept = append(kept, f)
		}
	}
	s.fields = kept
}

// Write writes the settings, indented two spaces, through a temporary file
// so a failure never leaves the file half written.
func (s *Settings) Write(path string) error {
	b, err := encode(s.fields)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "  "); err != nil {
		return err
	}
	out.WriteByte('\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.json")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(out.Bytes()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if info, err := os.Stat(path); err == nil {
		if err := os.Chmod(tmp.Name(), info.Mode().Perm()); err != nil {
			return err
		}
	}
	return os.Rename(tmp.Name(), path)
}

// OurStatusLine is the statusLine entry that runs command.
func OurStatusLine(command string) json.RawMessage {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	// Written as people type it: > stays >, not \u003e.
	enc.SetEscapeHTML(false)
	if err := enc.Encode(struct {
		Type    string `json:"type"`
		Command string `json:"command"`
	}{"command", command}); err != nil {
		return nil
	}
	return bytes.TrimSpace(b.Bytes())
}

// IsOurs reports whether a statusLine entry runs luma-hud render, by any
// path.
func IsOurs(entry json.RawMessage) bool {
	_, ok := ExecutableOf(entry)
	return ok
}

// ExecutableOf returns how a statusLine entry names luma-hud: a bare name,
// a path starting with ~ or $HOME, or an absolute path. It is false when the
// entry does not run luma-hud render.
func ExecutableOf(entry json.RawMessage) (string, bool) {
	var v struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(entry, &v) != nil {
		return "", false
	}
	// Only the first command counts: a fallback after || is left alone.
	first, _, _ := strings.Cut(v.Command, "||")
	first = strings.TrimSuffix(strings.TrimSpace(first), "2>/dev/null")
	exe, found := strings.CutSuffix(strings.TrimSpace(first), " render")
	if !found {
		return "", false
	}
	exe = strings.Trim(exe, `"'`)
	if filepath.Base(exe) != "luma-hud" {
		return "", false
	}
	return exe, true
}

// CommandFor is the status line command for a luma-hud executable at path:
// relative to $HOME where it can be, so no username is written into a file
// that may be shared, such as one kept in a dotfiles repository. $HOME, not
// ~, because it expands anywhere in a word, quoted or not.
func CommandFor(path, home string) string {
	if home != "" {
		if rel, err := filepath.Rel(home, path); err == nil && !strings.HasPrefix(rel, "..") && rel != "." {
			if needsQuotes(rel) {
				return `"$HOME/` + escape(rel) + `" render`
			}
			return "$HOME/" + rel + " render"
		}
	}
	if needsQuotes(path) {
		return `"` + escape(path) + `" render`
	}
	return path + " render"
}

// needsQuotes reports whether a path needs quoting for the shell.
func needsQuotes(p string) bool {
	return strings.ContainsAny(p, " \t\"'$`\\")
}

// escape makes a path safe inside double quotes.
func escape(p string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`").Replace(p)
}

// Expand turns a command's executable into a path to check: ~ and $HOME
// become the home folder. A bare name is returned as it is.
func Expand(exe, home string) string {
	switch {
	case strings.HasPrefix(exe, "~/"):
		return filepath.Join(home, exe[2:])
	case strings.HasPrefix(exe, "$HOME/"):
		return filepath.Join(home, exe[len("$HOME/"):])
	default:
		return exe
	}
}

// Command returns a statusLine entry's command, for showing.
func Command(entry json.RawMessage) string {
	var v struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(entry, &v) != nil || v.Command == "" {
		return string(entry)
	}
	return v.Command
}
