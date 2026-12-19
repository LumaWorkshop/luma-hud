package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// EditError is a file luma-hud set cannot change safely, such as a key
// written inside an inline table: the person changes that line by hand (S5).
type EditError struct {
	Line int
	Msg  string
}

func (e *EditError) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Msg) }

// Set returns the settings file text with key set to a value as it goes in
// the file, such as 30 or "500MB". It changes only the key's line, or adds
// one under the key's table, so comments and order are kept; it never
// rewrites the file (S5).
func Set(text, key, value string) (string, error) {
	lines := splitLines(text)
	if at, err := find(lines, key); err != nil {
		return "", err
	} else if at >= 0 {
		lines[at] = replaceValue(lines[at], value)
		return joinLines(lines), nil
	}
	table, sub := tableOf(key)
	if table == "" {
		// A key with no table goes before the first table, or TOML would
		// read it as inside that table.
		at := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "[") })
		if at < 0 {
			return joinLines(append(lines, sub+" = "+value)), nil
		}
		return joinLines(slices.Insert(lines, at, sub+" = "+value, "")), nil
	}
	if at := lastLineOf(lines, table); at >= 0 {
		lines = append(lines[:at+1], append([]string{sub + " = " + value}, lines[at+1:]...)...)
		return joinLines(lines), nil
	}
	if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) != "" {
		lines = append(lines, "")
	}
	lines = append(lines, "["+table+"]", sub+" = "+value)
	return joinLines(lines), nil
}

// Unset returns the text without key's line, and whether it was there.
func Unset(text, key string) (string, bool, error) {
	lines := splitLines(text)
	at, err := find(lines, key)
	if err != nil || at < 0 {
		return text, false, err
	}
	lines = append(lines[:at], lines[at+1:]...)
	return joinLines(dropEmptyTable(lines, at)), true, nil
}

// dropEmptyTable removes the header above line at when its table is left
// with no lines, and the blank line before it, so unset leaves no empty
// [git.branch] behind.
func dropEmptyTable(lines []string, at int) []string {
	h := at - 1
	for h >= 0 && strings.TrimSpace(lines[h]) == "" {
		h--
	}
	if h < 0 || !strings.HasPrefix(strings.TrimSpace(lines[h]), "[") {
		return lines
	}
	next := at
	for next < len(lines) && strings.TrimSpace(lines[next]) == "" {
		next++
	}
	if next < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[next]), "[") {
		return lines
	}
	from := h
	if from > 0 && strings.TrimSpace(lines[from-1]) == "" {
		from--
	}
	lines = append(lines[:from], lines[h+1:]...)
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	return lines
}

// find is the index of the line that sets key, or -1. A key written in a
// form a single line cannot safely change is an EditError.
func find(lines []string, key string) (int, error) {
	table := ""
	for i, line := range lines {
		t := strings.TrimSpace(line)
		switch {
		case t == "" || strings.HasPrefix(t, "#"):
			continue
		case strings.HasPrefix(t, "["):
			table = header(t)
			continue
		}
		name, value, ok := strings.Cut(t, "=")
		if !ok {
			continue
		}
		full := dotted(name)
		if table != "" {
			full = table + "." + full
		}
		v := strings.TrimSpace(value)
		multi := strings.HasPrefix(v, `"""`) || strings.HasPrefix(v, "'''")
		switch {
		case full == key && (multi || (strings.HasPrefix(v, "[") && !strings.Contains(v, "]")) || strings.HasPrefix(v, "{")):
			return -1, &EditError{Line: i + 1, Msg: "written in a form only a person can change safely"}
		case strings.HasPrefix(key, full+".") && strings.HasPrefix(v, "{"):
			return -1, &EditError{Line: i + 1, Msg: key + " is inside an inline table, which only a person can change safely"}
		case full == key:
			return i, nil
		case multi:
			return -1, &EditError{Line: i + 1, Msg: "a multi-line string, which luma-hud set does not read past"}
		}
	}
	return -1, nil
}

// header is a table's name from its header line: [git.branch] is
// "git.branch".
// An array of tables, or a quoted name, can never hold a setting's key.
func header(t string) string {
	if strings.HasPrefix(t, "[[") || strings.ContainsAny(t, `"'`) {
		return "\x00"
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(t, "["), "]")
	return dotted(name)
}

// dotted is a key with the spaces TOML allows around its dots removed.
func dotted(name string) string {
	parts := strings.Split(strings.TrimSpace(name), ".")
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
	}
	return strings.Join(parts, ".")
}

// replaceValue swaps a key line's value, keeping its key, spacing and any
// comment after it.
func replaceValue(line, value string) string {
	eq := strings.Index(line, "=")
	rest := line[eq+1:]
	lead := len(rest) - len(strings.TrimLeft(rest, " \t"))
	v := rest[lead:]
	end := valueEnd(v)
	return line[:eq+1] + rest[:lead] + value + v[end:]
}

// valueEnd is where a one-line value ends: after its closing quote or
// bracket, or before the spaces and comment that follow a bare value.
func valueEnd(v string) int {
	switch {
	case strings.HasPrefix(v, `"`):
		for i := 1; i < len(v); i++ {
			switch v[i] {
			case '\\':
				i++
			case '"':
				return i + 1
			}
		}
		return len(v)
	case strings.HasPrefix(v, "'"):
		if i := strings.Index(v[1:], "'"); i >= 0 {
			return i + 2
		}
		return len(v)
	case strings.HasPrefix(v, "["):
		if i := strings.Index(v, "]"); i >= 0 {
			return i + 1
		}
		return len(v)
	}
	end := len(v)
	if i := strings.Index(v, "#"); i >= 0 {
		end = i
	}
	return len(strings.TrimRight(v[:end], " \t"))
}

// tableOf splits a key into the table it goes under and its name there:
// git.branch.max_length is [git.branch] max_length, and
// models.claude-sonnet.effort_expensive_from is [models.claude-sonnet]
// effort_expensive_from.
func tableOf(key string) (string, string) {
	if rest, ok := strings.CutPrefix(key, "models."); ok {
		name, sub, _ := strings.Cut(rest, ".")
		return "models." + name, sub
	}
	i := strings.LastIndex(key, ".")
	if i < 0 {
		return "", key
	}
	return key[:i], key[i+1:]
}

// lastLineOf is the last key line under table's header, or the header itself
// when the table is empty; -1 when there is no such header.
func lastLineOf(lines []string, table string) int {
	at := -1
	in := false
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") {
			in = header(t) == table
			if in {
				at = i
			}
			continue
		}
		if in && t != "" && !strings.HasPrefix(t, "#") {
			at = i
		}
	}
	return at
}

func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// errNotApplied means an edit did not read back as intended.
var errNotApplied = errors.New("the change did not read back as intended")

// Verify checks edited text reads back with key at want, or without it when
// want is empty, and that the edit added no problem the text did not have.
func Verify(before, after, key, want string) error {
	got, problems := Parse(after)
	_, had := Parse(before)
	if len(problems) > len(had) || got[key] != want {
		return errNotApplied
	}
	return nil
}
