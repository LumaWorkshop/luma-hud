package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	design := func(name, front string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, name), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "design.md"), []byte(front), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	design("even", "---\ntype: design\nversion: 2\n---\n")
	design("ahead", "---\nversion: 5\n---\n")
	design("behind", "---\nversion: 1\n---\n")
	design("bare", "# no front matter\n")
	groups := designs([]segment.Group{
		{Name: "group.even", DesignVersion: 2},
		{Name: "group.ahead", DesignVersion: 4},
		{Name: "group.behind", DesignVersion: 2},
		{Name: "group.bare", DesignVersion: 1},
		{Name: "group.missing", DesignVersion: 1},
	})
	warnings, errs := check(dir, groups)
	if len(warnings) != 1 || !strings.Contains(warnings[0], "ahead is designed at v5, but the code draws v4") {
		t.Errorf("warnings = %q", warnings)
	}
	want := []string{"behind: the code says it draws v2", "bare: no front matter", "missing: no design"}
	if len(errs) != len(want) {
		t.Fatalf("errors = %q, want %d", errs, len(want))
	}
	for i, w := range want {
		if !strings.HasPrefix(errs[i], w) {
			t.Errorf("errors[%d] = %q, want it to start %q", i, errs[i], w)
		}
	}
}

// TestRepository checks this repository's designs: no code ahead of its
// design, and every segment group and preset with one.
func TestRepository(t *testing.T) {
	_, errs := check("../../docs/design/segment-groups", designs(segment.Groups(segment.Settings{})))
	_, more := check("../../docs/design/presets", presets())
	for _, e := range append(errs, more...) {
		t.Error(e)
	}
}
