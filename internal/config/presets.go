package config

import "slices"

// Preset is a view built into Luma HUD (glossary, Preset): the settings
// it overrides, written as a view file writes them, and the version of its
// design it draws (docs/design/views/plan.md, choice 5).
type Preset struct {
	Name string
	// DesignVersion is the version of docs/design/presets/<name>/design.md
	// these values draw; scripts/check warns when the design is ahead.
	DesignVersion int
	// Values are the settings it overrides, by key; every other view key
	// takes its default.
	Values map[string]string
}

// Presets are the presets, in the order view list shows them.
func Presets() []Preset {
	return []Preset{
		// balanced's choices are the defaults (v0.4.1), so it overrides
		// nothing.
		{Name: "balanced", DesignVersion: 2, Values: map[string]string{}},
		{Name: "minimal", DesignVersion: 2, Values: map[string]string{
			"context.gauge.show":                "never",
			"context.percent.show":              "always",
			"context.tokens.show":               "never",
			"usage.five_hour.show":              "auto",
			"usage.five_hour.show_when":         "[off_pace, wont_make_it]",
			"cost.session.show":                 "auto",
			"cost.session.show_when":            "[over_warn, over_critical]",
			"project.folder_name.show":          "never",
			"git.detached.show":                 "never",
			"git.commits_behind_indicator.show": "never",
			"git.commits_behind.show":           "never",
			"git.commits_ahead_indicator.show":  "never",
			"git.commits_ahead.show":            "never",
		}},
		{Name: "detailed", DesignVersion: 3, Values: map[string]string{
			"layout.line_max":                         "2",
			"usage.seven_day.show":                    "always",
			"project.folder_name.trailing_slash":      "true",
			"group.project_overview.starts_from_line": "2",
			"group.git_overview.starts_from_line":     "2",
		}},
	}
}

// PresetNamed is the preset of that name, if there is one.
func PresetNamed(name string) (Preset, bool) {
	presets := Presets()
	i := slices.IndexFunc(presets, func(p Preset) bool { return p.Name == name })
	if i < 0 {
		return Preset{}, false
	}
	return presets[i], true
}
