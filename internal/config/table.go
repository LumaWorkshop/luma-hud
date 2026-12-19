package config

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// Kind is what sort of value a setting holds, and so how it is written:
// in the file, after luma-hud set, and in luma-hud settings, the same way
// (docs/design/research-settings.md, S8).
type Kind int

// The kinds of setting.
const (
	KindChoice   Kind = iota + 1 // one word of a few, such as value or segment
	KindText                     // short text, such as the separator
	KindNumber                   // a whole number, such as tokens
	KindShare                    // a percentage, such as 10%
	KindSize                     // a size, such as 100MB
	KindDuration                 // a length of time, such as 1h
	KindSwitch                   // true or false
	KindList                     // words from a few, such as [warn, critical]
)

// Setting is one row of the settings table: a key, its default, the check
// a value must pass, and what it is for.
type Setting struct {
	Key         string
	Kind        Kind
	Default     string
	Description string
	// Choices are the words a KindChoice or KindList setting allows.
	Choices []string
	// Min and Max bound a number, share, size or duration, in its base unit:
	// tokens, points, percent, bytes or seconds. Max zero means no bound.
	Min, Max int64
	// PerModel settings may also be set for one model, under
	// models.<name> (S11).
	PerModel bool
}

// Table is every setting Luma HUD reads, in the order luma-hud settings
// lists them (S1). A test fails if any lacks a description.
func Table() []Setting {
	return append(v03Table(), segmentTable(segment.Groups(segment.Settings{}))...)
}

// v03Table is the settings v0.3's render reads, until v0.4's switch
// (docs/design/mvp-roadmap.md, phase 5).
func v03Table() []Setting {
	return []Setting{
		{Key: "slim.default", Kind: KindChoice, Default: "slim.core", Choices: []string{"slim.core", "slim.minimal"},
			Description: "The slim view shown by default"},
		{Key: "context.thresholds.warn_tokens", Kind: KindNumber, Default: "128000", Min: 1000, PerModel: true,
			Description: "Context turns warn at this many tokens, for a model the model table does not know"},
		{Key: "context.thresholds.wrap_up_tokens", Kind: KindNumber, Default: "40000", Min: 0,
			Description: "Context turns critical when fewer tokens than this remain before compaction"},
		{Key: "context.thresholds.wrap_up_share", Kind: KindShare, Default: "10%", Min: 0, Max: 50,
			Description: "The same, as a share of the auto-compact window; the larger of the two applies"},
		{Key: "five_hour.pace.critical_margin", Kind: KindNumber, Default: "5", Min: 0, Max: 50,
			Description: "Points over pace, past the warn tolerance, where the five-hour window turns critical"},
		{Key: "layout.separator.default", Kind: KindText, Default: "|", Max: 3,
			Description: "The separator between segment groups, at most 3 columns"},
		{Key: "branch.cap", Kind: KindNumber, Default: "50", Min: 8,
			Description: "The most columns the branch takes, however wide the terminal"},
		{Key: "style.reach", Kind: KindChoice, Default: "value", Choices: []string{"value", "segment"},
			Description: "How far color reaches: the value alone, or the whole segment"},
		{Key: "style.scheme", Kind: KindChoice, Default: "default", Choices: []string{"default", "none"},
			Description: "The color scheme; none for no color"},
		{Key: "log.max_size", Kind: KindSize, Default: "100MB", Min: 10 << 20,
			Description: "The most the log folder holds; the oldest files go first"},
		{Key: "debug.for", Kind: KindDuration, Default: "1h", Min: 60,
			Description: "How long luma-hud debug on lasts unless told otherwise"},
		{Key: "model.effort.disabled", Kind: KindSwitch, Default: "false",
			Description: "Hide effort, such as (high), after the model"},
		{Key: "context.gauge.disabled", Kind: KindSwitch, Default: "false",
			Description: "Hide the context gauge, keeping its percent"},
		{Key: "five_hour.disabled", Kind: KindSwitch, Default: "false",
			Description: "Hide the five-hour window"},
		{Key: "branch.disabled", Kind: KindSwitch, Default: "false",
			Description: "Hide the branch, and never run Git"},
	}
}

// modelName is a model's name as Luma HUD writes it, the model's id
// normalized (S11): lowercase letters, digits and hyphens.
var modelName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// errUnknownKey means a key names no setting.
var errUnknownKey = errors.New("no setting is called that")

// Lookup finds the setting a key names. A per-model key,
// models.<name>.<setting>, returns its setting and the model's name.
func Lookup(key string) (Setting, string, error) {
	if rest, ok := strings.CutPrefix(key, "models."); ok {
		name, sub, found := strings.Cut(rest, ".")
		if !found || !modelName.MatchString(name) {
			return Setting{}, "", errUnknownKey
		}
		for _, s := range Table() {
			if s.Key == sub && s.PerModel {
				return s, name, nil
			}
		}
		return Setting{}, "", errUnknownKey
	}
	for _, s := range Table() {
		if s.Key == key {
			return s, "", nil
		}
	}
	return Setting{}, "", errUnknownKey
}

// Nearest is the key closest to an unknown one, for "Did you mean", or empty
// when none is close.
func Nearest(key string) string {
	best, bestDist := "", 4
	for _, s := range Table() {
		if d := distance(key, s.Key); d < bestDist {
			best, bestDist = s.Key, d
		}
	}
	return best
}

// distance is the edit distance between a and b.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// Parse checks a value as a person writes it, after luma-hud set, and
// returns it in its one written form: "500mb" becomes "500MB".
func (s Setting) Parse(text string) (string, error) {
	t := strings.TrimSpace(text)
	switch s.Kind {
	case KindChoice:
		for _, c := range s.Choices {
			if t == c {
				return t, nil
			}
		}
		return "", fmt.Errorf("allowed: %s", strings.Join(s.Choices, ", "))
	case KindText:
		if text == "" || strings.ContainsFunc(text, isControl) {
			return "", errors.New("give visible text")
		}
		if utf8.RuneCountInString(text) > int(s.Max) {
			return "", fmt.Errorf("at most %d columns", s.Max)
		}
		return text, nil
	case KindNumber:
		n, err := strconv.ParseInt(strings.ReplaceAll(t, "_", ""), 10, 64)
		if err != nil {
			return "", errors.New("give a whole number, such as " + s.Default)
		}
		return strconv.FormatInt(n, 10), s.bound(n, strconv.FormatInt)
	case KindShare:
		n, err := strconv.ParseInt(strings.TrimSuffix(t, "%"), 10, 64)
		if err != nil || !strings.HasSuffix(t, "%") {
			return "", errors.New("give a percentage, such as " + s.Default)
		}
		return strconv.FormatInt(n, 10) + "%", s.bound(n, func(v int64, _ int) string { return strconv.FormatInt(v, 10) + "%" })
	case KindSize:
		n, written, err := parseSize(t)
		if err != nil {
			return "", errors.New("give a size, such as " + s.Default)
		}
		return written, s.bound(n, func(v int64, _ int) string { return formatSize(v) })
	case KindDuration:
		t = strings.ToLower(t)
		d, err := ParseDuration(t)
		if err != nil {
			return "", errors.New("give a length, such as 30m, 3h or 2d")
		}
		return t, s.bound(int64(d/time.Second), func(v int64, _ int) string {
			return formatSeconds(v)
		})
	case KindSwitch:
		if t == "true" || t == "false" {
			return t, nil
		}
		return "", errors.New("allowed: true, false")
	case KindList:
		return s.parseList(t)
	}
	return "", errors.New("unknown kind of setting")
}

// bound checks n against the setting's limits, shown in its own form.
func (s Setting) bound(n int64, show func(int64, int) string) error {
	switch {
	case n < s.Min:
		return fmt.Errorf("must be %s or more", show(s.Min, 10))
	case s.Max > 0 && n > s.Max:
		return fmt.Errorf("must be %s or less", show(s.Max, 10))
	}
	return nil
}

// FromFile turns a value as TOML decoded it into its written form, checking
// it is written as S8 says: a number or a switch bare, anything else quoted.
func (s Setting) FromFile(v any) (string, error) {
	switch x := v.(type) {
	case int64:
		if s.Kind != KindNumber {
			return "", s.wrongType()
		}
		return s.Parse(strconv.FormatInt(x, 10))
	case bool:
		if s.Kind != KindSwitch {
			return "", s.wrongType()
		}
		return strconv.FormatBool(x), nil
	case string:
		if s.Kind == KindNumber || s.Kind == KindSwitch || s.Kind == KindList {
			return "", s.wrongType()
		}
		return s.Parse(x)
	case []any:
		if s.Kind != KindList {
			return "", s.wrongType()
		}
		words := make([]string, 0, len(x))
		for _, item := range x {
			w, ok := item.(string)
			if !ok {
				return "", s.wrongType()
			}
			words = append(words, w)
		}
		if len(words) == 0 {
			return "[]", nil
		}
		return s.parseList(strings.Join(words, " "))
	}
	return "", s.wrongType()
}

// wrongType says how the setting is written in the file.
func (s Setting) wrongType() error {
	switch s.Kind {
	case KindNumber, KindSwitch:
		return fmt.Errorf("write it without quotes, such as %s", s.Default)
	case KindList:
		return fmt.Errorf("write it as a list, such as %s", s.TOML(s.Default))
	default:
		return fmt.Errorf("write it in quotes, such as %q", s.Default)
	}
}

// TOML is a written value as it goes in the file: bare for a number or a
// switch, quoted otherwise.
func (s Setting) TOML(written string) string {
	if s.Kind == KindNumber || s.Kind == KindSwitch {
		return written
	}
	if s.Kind == KindList {
		words := Words(written)
		quoted := make([]string, len(words))
		for i, w := range words {
			quoted[i] = strconv.Quote(w)
		}
		return "[" + strings.Join(quoted, ", ") + "]"
	}
	return strconv.Quote(written)
}

// ParseDuration reads a length such as 30m, 3h or 2d.
func ParseDuration(s string) (time.Duration, error) {
	var d time.Duration
	var err error
	if days, ok := strings.CutSuffix(s, "d"); ok {
		var n float64
		n, err = strconv.ParseFloat(days, 64)
		d = time.Duration(n * float64(24*time.Hour))
	} else {
		d, err = time.ParseDuration(s)
	}
	if err != nil || d <= 0 {
		return 0, errors.New("not a length")
	}
	return d, nil
}

// sizeUnit is a size a person may write, in bytes.
type sizeUnit struct {
	unit  string
	bytes int64
}

// sizeUnits are the sizes a person may write, largest first.
func sizeUnits() []sizeUnit {
	return []sizeUnit{{"GB", 1 << 30}, {"MB", 1 << 20}, {"KB", 1 << 10}}
}

// parseSize reads a size such as 100MB or 1gb, and returns its bytes and its
// written form.
func parseSize(s string) (int64, string, error) {
	up := strings.ToUpper(s)
	for _, u := range sizeUnits() {
		if num, ok := strings.CutSuffix(up, u.unit); ok {
			n, err := strconv.ParseInt(num, 10, 64)
			if err != nil || n <= 0 || n > math.MaxInt64/u.bytes {
				return 0, "", errors.New("not a size")
			}
			return n * u.bytes, strconv.FormatInt(n, 10) + u.unit, nil
		}
	}
	return 0, "", errors.New("not a size")
}

// formatSize writes bytes in the largest unit that divides them.
func formatSize(n int64) string {
	for _, u := range sizeUnits() {
		if n%u.bytes == 0 {
			return strconv.FormatInt(n/u.bytes, 10) + u.unit
		}
	}
	return strconv.FormatInt(n, 10) + "B"
}

// isControl reports a control character, which could recolor the line.
func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)
}

// formatSeconds writes seconds in the largest unit that divides them: 1h,
// 30m, 45s.
func formatSeconds(n int64) string {
	switch {
	case n%86400 == 0:
		return strconv.FormatInt(n/86400, 10) + "d"
	case n%3600 == 0:
		return strconv.FormatInt(n/3600, 10) + "h"
	case n%60 == 0:
		return strconv.FormatInt(n/60, 10) + "m"
	}
	return strconv.FormatInt(n, 10) + "s"
}

// emptyList are the words that mean an empty list, as luma-hud set takes
// them: written [] in the file.
func emptyList(t string) bool { return t == "none" || t == "null" || t == "[]" || t == "" }

// parseList checks a list's words, written apart by spaces or commas, each
// one of its choices, and returns its one written form: [warn, critical], or
// [] for none.
func (s Setting) parseList(t string) (string, error) {
	if emptyList(t) {
		return "[]", nil
	}
	words := Words(t)
	for _, w := range words {
		if !slices.Contains(s.Choices, w) {
			if len(s.Choices) == 0 {
				return "", errors.New("allowed: none")
			}
			return "", fmt.Errorf("allowed: %s, or none", strings.Join(s.Choices, ", "))
		}
	}
	return "[" + strings.Join(words, ", ") + "]", nil
}

// Words are a list's words, as written in any of its forms: [a, b], a b,
// or a,b; none for an empty list.
func Words(written string) []string {
	t := strings.TrimSpace(written)
	if emptyList(t) {
		return nil
	}
	return strings.FieldsFunc(t, func(r rune) bool { return r == ' ' || r == ',' || r == '[' || r == ']' })
}
