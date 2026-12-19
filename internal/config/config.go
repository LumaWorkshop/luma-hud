package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Settings is every setting the renderer reads.
type Settings struct {
	// View is slim.default: the slim view shown.
	View string
	// Separator is layout.separator.default: the glyph between segment
	// groups on one line.
	Separator string
	// GaugeCells is how many cells the context gauge has.
	GaugeCells int
	// Context is when context used turns warn and critical.
	Context collect.ContextThresholds
	// Pace is when the five-hour window turns warn and critical.
	Pace collect.Pace
	// StyleReach is style.reach: "value" colors only a segment's value, such
	// as its percent; "segment" colors the whole segment.
	StyleReach string
	// Scheme is style.scheme: "default", or "none" for no color.
	Scheme string
	// BranchCap is branch.cap: the most columns the branch takes, however
	// wide the terminal.
	BranchCap int
	// Disabled holds the segments and segment parts turned off, by name or
	// part path, such as "branch" or "model.effort" (S2).
	Disabled map[string]bool
	// LogMaxSize is log.max_size, in bytes.
	LogMaxSize int64
	// DebugFor is debug.for: how long debug mode lasts by default.
	DebugFor time.Duration
	// Deadline bounds all collection for one render (ADR-0015).
	Deadline time.Duration
	// Choices are v0.4's: what shows and what is colored.
	Choices Choices
	// Segments are v0.4's settings about the segments' values.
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
	for k, w := range written {
		r.Values[k] = Value{Written: w, From: FromFile}
	}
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

// flatten turns nested tables into dotted keys: [branch] cap = 30 becomes
// branch.cap.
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
// defaults; per-model overrides, models.<name>.<setting>, become the context
// thresholds' Overrides.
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
	share, err := strconv.Atoi(strings.TrimSuffix(get("context.thresholds.wrap_up_share"), "%"))
	errs = append(errs, err)
	size, _, err := parseSize(get("log.max_size"))
	errs = append(errs, err)
	debugFor, err := ParseDuration(get("debug.for"))
	errs = append(errs, err)

	overrides := map[string]int{}
	for key, w := range written {
		if s, name, err := Lookup(key); err == nil && name != "" && s.Key == "context.thresholds.warn_tokens" {
			n, err := strconv.Atoi(w)
			errs = append(errs, err)
			overrides[name] = n
		}
	}
	disabled := map[string]bool{}
	for _, s := range Table() {
		if part, ok := strings.CutSuffix(s.Key, ".disabled"); ok && get(s.Key) == "true" {
			disabled[part] = true
		}
	}

	s := Settings{
		View:       get("slim.default"),
		Separator:  get("layout.separator.default"),
		GaugeCells: 8,
		StyleReach: get("style.reach"),
		Scheme:     get("style.scheme"),
		BranchCap:  num("branch.cap"),
		Disabled:   disabled,
		LogMaxSize: size,
		DebugFor:   debugFor,
		// git status takes about 5 ms in a small repository; 40 ms leaves
		// room under R7's 50 ms for the render itself. Measured 2026-12-17.
		Deadline:         40 * time.Millisecond,
		Choices:          choices(segment.Groups(segment.Settings{}), get),
		Segments:         segmentSettings(written, get, num),
		PreferredLineMax: num("layout.preferred_line_max"),
		Context: collect.ContextThresholds{
			Overrides:         overrides,
			Models:            models(),
			WarnTokensDefault: num("context.thresholds.warn_tokens"),
			WrapUpTokens:      num("context.thresholds.wrap_up_tokens"),
			WrapUpShare:       float64(share) / 100,
			CompactBuffer:     33_000,
		},
		Pace: collect.Pace{
			Start: 15, Floor: 3, FloorFrom: 20, FloorUntil: 50, End: 10,
			CriticalCap: 5, CriticalMargin: float64(num("five_hour.pace.critical_margin")),
		},
	}
	return s, errors.Join(errs...)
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
