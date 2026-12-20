package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Settings is every setting the renderer reads.
type Settings struct {
	// Separator is layout.separator.default: the glyph between segment
	// groups on one line.
	Separator string
	// Scheme is style.scheme: "default", or "none" for no color.
	Scheme string
	// LogMaxSize is log.max_size, in bytes.
	LogMaxSize int64
	// DebugFor is debug.for: how long debug mode lasts by default.
	DebugFor time.Duration
	// SessionKeepFor is session.keep_for: how long a session's files are
	// kept when its harness gives no transcript to go by.
	SessionKeepFor time.Duration
	// AskUnsaved is view.unsaved_changes = ask: ask before loading another
	// view loses unsaved changes, rather than discarding them.
	AskUnsaved bool
	// Deadline bounds all collection for one render (ADR-0015).
	Deadline time.Duration
	// Choices are what shows and what is colored.
	Choices Choices
	// Segments are the settings about the segments' values.
	Segments segment.Settings
	// PreferredLineMax is layout.preferred_line_max: the most lines a person
	// would like, which decides when a segment group shrinks rather than
	// falls (P32).
	PreferredLineMax int
}

// Defaults are the built-in settings. Every number is a proposal to revisit
// with real use; see the roadmap's To revisit.
func Defaults() Settings {
	s, _ := apply(defaultValues())
	return s
}

// Source is where a setting's value came from, as luma-hud settings shows it.
type Source string

// The sources, lowest layer first (ADR-0008). v0.3 reads two (S3).
const (
	FromDefault Source = "default"
	FromFile    Source = "config.toml"
	// FromSession is a session's own file, layered over config.toml while
	// it is the newer (agent-interface/plan.md, choices 1 and 2).
	FromSession Source = "this session"
)

// Value is one setting's effective value, as written, and where it came from.
type Value struct {
	Written string
	From    Source
}

// Problem is something wrong in the settings file. A problem never costs the
// line: what is wrong is ignored and the default used (S7).
type Problem struct {
	// Key is the setting the problem is about; empty for the whole file.
	Key string
	// Line is where in the file, when known.
	Line int
	// Msg says what is wrong, in plain words.
	Msg string
	// Unknown marks a key that names no setting: a warning, not a problem.
	Unknown bool
}

func (p Problem) String() string {
	switch {
	case p.Key != "" && p.Unknown:
		if near := Nearest(p.Key); near != "" {
			return fmt.Sprintf("unknown key %s; did you mean %s?", p.Key, near)
		}
		return "unknown key " + p.Key
	case p.Key != "":
		return p.Key + ": " + p.Msg
	case p.Line > 0:
		return fmt.Sprintf("line %d: %s", p.Line, p.Msg)
	}
	return p.Msg
}

// Resolved is the settings in effect, every value with its source, and what
// was wrong in the file.
type Resolved struct {
	Settings Settings
	// Path is the settings file read, whether or not it exists.
	Path string
	// SessionPath is the session's own file, when one was asked for,
	// whether or not it exists; SessionUsed says it was layered on.
	SessionPath string
	SessionUsed bool
	// View is the view in effect, and its unsaved changes.
	View View
	// Values are the effective values, by key; per-model overrides are keyed
	// models.<name>.<setting>.
	Values map[string]Value
	// Problems are what was wrong in the file.
	Problems []Problem
}

// Resolve returns the effective settings, lowest layer to highest
// (ADR-0008): the built-in defaults, then config.toml (S3). The file is read
// on every call; a file that is missing is no problem, and one that is wrong
// never costs the line.
func Resolve(getenv func(string) string) Resolved {
	return ResolveFor(getenv, "")
}

// ResolveFor is Resolve for one session: the session's own file is layered
// over config.toml when it is the newer of the two, whole, and not at all
// when config.toml changed since (choice 2). An empty session is Resolve.
func ResolveFor(getenv func(string) string, session string) Resolved {
	return resolve(getenv, session, nil, nil)
}

// ResolveWith is ResolveFor with changes layered on top, saved nowhere, as
// print --with and --without do (ADR-0021): each key in with takes its
// value, written as set takes it, and view.active among them picks the view
// in effect; each key in without is as if unset, so it takes the view's
// value, or its default. A key or value set would refuse is refused here
// too.
func ResolveWith(getenv func(string) string, session string, with map[string]string, without []string) (Resolved, error) {
	over := map[string]string{}
	for key, value := range with {
		s, _, err := Lookup(key)
		if err != nil {
			return Resolved{}, unknownKey(key)
		}
		written, err := s.Parse(value)
		if err != nil {
			return Resolved{}, fmt.Errorf("%s cannot be %s: %w", key, value, err)
		}
		over[key] = written
	}
	for _, key := range without {
		if _, _, err := Lookup(key); err != nil {
			return Resolved{}, unknownKey(key)
		}
	}
	return resolve(getenv, session, over, without), nil
}

// resolve layers the settings, lowest first: the defaults, the view in
// effect, config.toml, the session's own file when it applies, then over;
// keys in without are taken out of config.toml and the session's file.
func resolve(getenv func(string) string, session string, over map[string]string, without []string) Resolved {
	r := Resolved{Values: map[string]Value{}}
	for k, w := range defaultValues() {
		r.Values[k] = Value{Written: w, From: FromDefault}
	}
	path, err := File(getenv)
	if err != nil {
		r.Settings = Defaults()
		return r
	}
	r.Path = path
	written, problems := ReadFile(path)
	r.Problems = problems
	var own map[string]string
	if session != "" {
		if file, err := SessionFile(getenv, session); err == nil {
			r.SessionPath = file
			if SessionApplies(path, file) {
				r.SessionUsed = true
				var problems []Problem
				own, problems = ReadFile(file)
				for _, p := range problems {
					p.Msg = "this session: " + p.Msg
					r.Problems = append(r.Problems, p)
				}
			}
		}
	}

	for _, key := range without {
		delete(written, key)
		delete(own, key)
	}
	// The view in effect sits between the defaults and config.toml: the
	// session's own view.active, else config.toml's, else the default
	// (docs/design/views/research.md, How a view is used).
	name, fromSession := DefaultView, false
	if w, ok := written["view.active"]; ok {
		name = w
	}
	if w, ok := own["view.active"]; ok {
		name, fromSession = w, true
	}
	if w, ok := over["view.active"]; ok {
		name = w
	}
	view, problems := loadView(getenv, name)
	r.Problems = append(r.Problems, problems...)
	if view.Name == "" {
		// A view gone falls back to the default, and doctor says so.
		view, _ = loadView(getenv, DefaultView)
		view.Missing = name
	}
	view.Session = fromSession
	for k, w := range view.Values {
		r.Values[k] = Value{Written: w, From: FromView(view)}
	}
	for k, w := range written {
		r.Values[k] = Value{Written: w, From: FromFile}
	}
	for k, w := range own {
		r.Values[k] = Value{Written: w, From: FromSession}
	}
	for k, w := range over {
		r.Values[k] = Value{Written: w, From: FromWith}
	}
	view.Unsaved = unsaved(view, written, own)
	r.View = view

	all := map[string]string{}
	for k, v := range r.Values {
		all[k] = v.Written
	}
	settings, err := apply(all)
	if err != nil {
		// Each value was checked as it was read, so this is a mistake in Luma
		// HUD itself; the defaults still draw a line.
		r.Problems = append(r.Problems, Problem{Msg: err.Error()})
		settings = Defaults()
	}
	r.Settings = settings
	return r
}

// unsaved are the view keys set in config.toml or the session's own file
// to a value the view in effect does not have: its unsaved changes.
func unsaved(view View, layers ...map[string]string) []string {
	defaults := defaultValues()
	seen := map[string]bool{}
	var keys []string
	for _, layer := range layers {
		for k, w := range layer {
			if !IsViewKey(k) || seen[k] {
				continue
			}
			has, ok := view.Values[k]
			if !ok {
				has = defaults[k]
			}
			if w != has {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	sort.Strings(keys)
	return keys
}

// FromWith is a value print --with layered on, saved nowhere.
const FromWith Source = "--with"

// unknownKey says a key names no setting, with the nearest that does.
func unknownKey(key string) error {
	if near := Nearest(key); near != "" {
		return fmt.Errorf("no setting is called %s; did you mean %s?", key, near)
	}
	return fmt.Errorf("no setting is called %s", key)
}

// ReadFile reads a settings file into written values by key, checking each
// against the settings table. A missing file holds nothing.
func ReadFile(path string) (map[string]string, []Problem) {
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []Problem{{Msg: "cannot read it: " + err.Error()}}
	}
	return Parse(string(data))
}

// Parse reads settings written as TOML. A syntax error loses the whole file;
// a bad value loses only itself.
func Parse(text string) (map[string]string, []Problem) {
	var raw map[string]any
	if _, err := toml.Decode(text, &raw); err != nil {
		var pe toml.ParseError
		if errors.As(err, &pe) {
			return nil, []Problem{{Line: pe.Position.Line, Msg: pe.Message}}
		}
		return nil, []Problem{{Msg: err.Error()}}
	}
	written := map[string]string{}
	var problems []Problem
	for key, v := range flatten("", raw) {
		s, _, err := Lookup(key)
		if err != nil {
			problems = append(problems, Problem{Key: key, Unknown: true})
			continue
		}
		w, err := s.FromFile(v)
		if err != nil {
			problems = append(problems, Problem{Key: key, Msg: err.Error()})
			continue
		}
		written[key] = w
	}
	sort.Slice(problems, func(i, j int) bool { return problems[i].Key < problems[j].Key })
	return written, problems
}

// flatten turns nested tables into dotted keys: [git.branch] max_length = 30
// becomes git.branch.max_length.
func flatten(prefix string, m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		if sub, ok := v.(map[string]any); ok {
			maps.Copy(out, flatten(key, sub))
			continue
		}
		out[key] = v
	}
	return out
}

// defaultValues are every setting's built-in value, as written.
func defaultValues() map[string]string {
	table := Table()
	m := make(map[string]string, len(table))
	for _, s := range table {
		m[s.Key] = s.Default
	}
	return m
}

// apply turns written values into Settings. Values not given take their
// defaults; per-model overrides, models.<name>.<setting>, are read with
// the segments' settings.
func apply(written map[string]string) (Settings, error) {
	get := func(key string) string {
		if w, ok := written[key]; ok {
			return w
		}
		s, _, _ := Lookup(key)
		return s.Default
	}
	var errs []error
	num := func(key string) int {
		n, err := strconv.Atoi(get(key))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", key, err))
		}
		return n
	}
	size, _, err := parseSize(get("log.max_size"))
	errs = append(errs, err)
	debugFor, err := ParseDuration(get("debug.for"))
	errs = append(errs, err)
	keepFor, err := ParseDuration(get("session.keep_for"))
	errs = append(errs, err)

	s := Settings{
		Separator:      get("layout.separator.default"),
		Scheme:         get("style.scheme"),
		LogMaxSize:     size,
		DebugFor:       debugFor,
		SessionKeepFor: keepFor,
		AskUnsaved:     get("view.unsaved_changes") == "ask",
		// git status takes about 5 ms in a small repository; 40 ms leaves
		// room under R7's 50 ms for the render itself. Measured 2026-12-17.
		Deadline:         40 * time.Millisecond,
		Choices:          choices(segment.Groups(segment.Settings{}), get),
		Segments:         segmentSettings(written, get, num),
		PreferredLineMax: lineMax(num("layout.preferred_line_max"), num("layout.line_max")),
	}
	return s, errors.Join(errs...)
}

// lineMax is the line max in effect: the view's own, layout.line_max, when
// it sets one, whether larger or smaller, else the preferred line max
// (docs/design/views/research.md, Each view's line max).
func lineMax(preferred, own int) int {
	if own > 0 {
		return own
	}
	return preferred
}

// errNoHome means neither the XDG variable nor HOME is set.
var errNoHome = errors.New("neither the XDG variable nor HOME is set")

// File is a person's settings for every project:
// $XDG_CONFIG_HOME/luma/luma-hud/config.toml, or
// ~/.config/luma/luma-hud/config.toml (ADR-0008).
func File(getenv func(string) string) (string, error) {
	dir, err := xdg(getenv, "XDG_CONFIG_HOME", ".config")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// StateDir is where Luma HUD keeps state, such as the last failure:
// $XDG_STATE_HOME/luma/luma-hud, or ~/.local/state/luma/luma-hud (ADR-0008).
func StateDir(getenv func(string) string) (string, error) {
	return xdg(getenv, "XDG_STATE_HOME", filepath.Join(".local", "state"))
}

// Harness names the harness in the folders sessions are kept under, so
// another harness's session ids never meet Claude Code's.
const Harness = "claude-code"

// sessionID is what a session id may hold to name a file: Claude Code's are
// UUIDs. Anything else names no file, so no id can reach another folder.
var sessionID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// ValidSessionID reports whether id can name a session's files.
func ValidSessionID(id string) bool { return sessionID.MatchString(id) }

// errSessionID means a session id that cannot name a file.
var errSessionID = errors.New("not a session id")

// SessionFile is a session's own settings:
// <state>/sessions/claude-code/<id>.toml (choice 1).
func SessionFile(getenv func(string) string, id string) (string, error) {
	if !ValidSessionID(id) {
		return "", errSessionID
	}
	dir, err := StateDir(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sessions", Harness, id+".toml"), nil
}

// SessionApplies reports whether a session's file is layered on: it exists,
// and config.toml is missing or older.
func SessionApplies(configFile, sessionFile string) bool {
	own, err := os.Stat(sessionFile)
	if err != nil {
		return false
	}
	everywhere, err := os.Stat(configFile)
	return err != nil || own.ModTime().After(everywhere.ModTime())
}

// CacheDir is where Luma HUD keeps what it can make again, such as each
// session's last update: $XDG_CACHE_HOME/luma/luma-hud, or
// ~/.cache/luma/luma-hud (ADR-0008).
func CacheDir(getenv func(string) string) (string, error) {
	return xdg(getenv, "XDG_CACHE_HOME", ".cache")
}

// xdg is Luma HUD's folder under an XDG base directory, or under its default
// in the home folder when the variable is unset.
func xdg(getenv func(string) string, variable, fallback string) (string, error) {
	if dir := getenv(variable); dir != "" {
		return filepath.Join(dir, "luma", "luma-hud"), nil
	}
	if home := getenv("HOME"); home != "" {
		return filepath.Join(home, fallback, "luma", "luma-hud"), nil
	}
	return "", errNoHome
}
