package config

// models is the model table: the numbers that differ by model, as data in
// code, each citing its source (docs/design/research-settings.md, S11).
// Names are model ids normalized, matched by their longest prefix, so
// "claude-opus" covers every Opus. A model the table does not have takes
// context.thresholds.warn_tokens; a person can override any entry in
// config.toml as [models.<name>], but almost never will.
func models() map[string]int {
	return map[string]int{
		// Context Arena MRCR, Opus 5: a tenth below its short-context score at
		// 128K tokens (docs/design/segment-groups/context_overview/research.md,
		// Agreed numbers).
		"claude-opus": 128_000,
		// The same source, Sonnet 5: from 32K tokens.
		"claude-sonnet": 32_000,
	}
}

// efforts is the model table's effort from which each model's effort is
// expensive (docs/design/segment-groups/model/design.md, Settings read). A
// model the table does not have takes effort_expensive_from.
func efforts() map[string]string {
	return map[string]string{
		"claude-opus":   "xhigh",
		"claude-sonnet": "xhigh",
		"claude-haiku":  "max",
	}
}
