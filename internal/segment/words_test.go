package segment_test

import (
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/segment"
)

// TestPlainWords checks every segment and condition has its plain words,
// which segments, explain and the anatomy print (docs/design/pipeline.md):
// a label no other segment uses, and a sentence about it. A condition
// several segments share says the same everywhere.
func TestPlainWords(t *testing.T) {
	labels := map[string]string{}
	conditions := map[string]segment.Condition{}
	for _, g := range segment.Groups(segment.Settings{}) {
		if g.DesignVersion < 1 {
			t.Errorf("%s: no DesignVersion", g.Name)
		}
		for _, s := range g.Segments {
			if s.Label == "" || !sentence(s.About) {
				t.Errorf("%s: Label %q, About %q: want both, About a sentence", s.Name, s.Label, s.About)
			}
			if other, ok := labels[s.Label]; ok {
				t.Errorf("%s: label %q already names %s", s.Name, s.Label, other)
			}
			labels[s.Label] = s.Name
			for _, c := range s.Conditions {
				if c.Label == "" || !sentence(c.About) {
					t.Errorf("%s, condition %s: Label %q, About %q: want both, About a sentence", s.Name, c.Name, c.Label, c.About)
				}
				if seen, ok := conditions[c.Name]; ok && (seen.Label != c.Label || seen.About != c.About) {
					t.Errorf("condition %s: worded differently on %s", c.Name, s.Name)
				}
				conditions[c.Name] = c
			}
		}
	}
}

func sentence(s string) bool {
	return s != "" && strings.ToUpper(s[:1]) == s[:1] && strings.HasSuffix(s, ".")
}
