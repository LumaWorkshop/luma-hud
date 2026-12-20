package config

import "testing"

// TestPresetValues checks every value a preset sets names a setting and
// reads as that setting takes it, written as a file would write it.
func TestPresetValues(t *testing.T) {
	t.Parallel()
	for _, p := range Presets() {
		for key, value := range p.Values {
			s, _, err := Lookup(key)
			if err != nil {
				t.Errorf("%s: %s names no setting", p.Name, key)
				continue
			}
			written, err := s.Parse(value)
			if err != nil || written != value {
				t.Errorf("%s: %s = %q reads as %q, %v", p.Name, key, value, written, err)
			}
		}
		if p.DesignVersion < 1 {
			t.Errorf("%s: no design version", p.Name)
		}
	}
}
