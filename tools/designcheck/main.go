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

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

func main() {
	warnings, errs := check("docs/design/segment-groups", segment.Groups(segment.Settings{}))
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
		fmt.Println("every segment group's code draws its design")
	}
}

// check compares each segment group with its design.md under dir.
func check(dir string, groups []segment.Group) (warnings, errs []string) {
	for _, g := range groups {
		name := strings.TrimPrefix(g.Name, "group.")
		file := filepath.Join(dir, name, "design.md")
		version, err := designVersion(file)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		switch {
		case version > g.DesignVersion:
			warnings = append(warnings, fmt.Sprintf("%s is designed at v%d, but the code draws v%d: follow docs/design/pipeline.md", name, version, g.DesignVersion))
		case version < g.DesignVersion:
			errs = append(errs, fmt.Sprintf("%s: the code says it draws v%d, but its design is at v%d", name, g.DesignVersion, version))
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
