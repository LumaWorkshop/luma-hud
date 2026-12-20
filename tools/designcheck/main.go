// Command designcheck compares each segment group's design with the code
// that draws it, for scripts/check (docs/design/pipeline.md). A design
// ahead of its code is a warning, since designing ahead is normal; code
// ahead of its design, or a segment group with no design, is an error.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lumaworkshop/luma-hud/internal/config"
	"github.com/lumaworkshop/luma-hud/internal/segment"
)

func main() {
	warnings, errs := check("docs/design/segment-groups", designs(segment.Groups(segment.Settings{})))
	w, e := check("docs/design/presets", presets())
	warnings, errs = append(warnings, w...), append(errs, e...)
	for _, w := range warnings {
		fmt.Println("warning: " + w)
	}
	for _, e := range errs {
		fmt.Fprintln(os.Stderr, "error: "+e)
	}
	if len(errs) > 0 {
		os.Exit(1)
	}
	if len(warnings) == 0 {
		fmt.Println("every segment group's and preset's code draws its design")
	}
}

// drawn is something the code draws from a design: its folder's name and
// the design version it draws.
type drawn struct {
	name    string
	version int
}

// designs are the segment groups, by their folders' names.
func designs(groups []segment.Group) []drawn {
	out := make([]drawn, 0, len(groups))
	for _, g := range groups {
		out = append(out, drawn{strings.TrimPrefix(g.Name, "group."), g.DesignVersion})
	}
	return out
}

// presets are the presets, by their folders' names.
func presets() []drawn {
	var out []drawn
	for _, p := range config.Presets() {
		out = append(out, drawn{p.Name, p.DesignVersion})
	}
	return out
}

// check compares each thing drawn with its design.md under dir.
func check(dir string, all []drawn) (warnings, errs []string) {
	for _, d := range all {
		file := filepath.Join(dir, d.name, "design.md")
		version, err := designVersion(file)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", d.name, err))
			continue
		}
		switch {
		case version > d.version:
			warnings = append(warnings, fmt.Sprintf("%s is designed at v%d, but the code draws v%d: follow docs/design/pipeline.md", d.name, version, d.version))
		case version < d.version:
			errs = append(errs, fmt.Sprintf("%s: the code says it draws v%d, but its design is at v%d", d.name, d.version, version))
		}
	}
	return warnings, errs
}

// designVersion reads version from a design.md's front matter.
func designVersion(file string) (int, error) {
	f, err := os.Open(filepath.Clean(file))
	if err != nil {
		return 0, fmt.Errorf("no design: %w", err)
	}
	defer func() { _ = f.Close() }()
	return frontVersion(f)
}

// frontVersion is the version in front matter between --- lines.
func frontVersion(r io.Reader) (int, error) {
	sc := bufio.NewScanner(r)
	if !sc.Scan() || sc.Text() != "---" {
		return 0, fmt.Errorf("no front matter")
	}
	for sc.Scan() && sc.Text() != "---" {
		if v, ok := strings.CutPrefix(sc.Text(), "version:"); ok {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return 0, fmt.Errorf("version %q is not a number", strings.TrimSpace(v))
			}
			return n, nil
		}
	}
	return 0, fmt.Errorf("no version in its front matter")
}
