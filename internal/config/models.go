package config

// efforts is the model table: the numbers that differ by model, as data in
// code, each citing its source (docs/design/research-settings.md, S11),
// matched by the longest prefix of the model's name. Here, the effort from
// which each model's effort is expensive (docs/design/segment-groups/model/design.md, Settings read). A
// model the table does not have takes effort_expensive_from.
func efforts() map[string]string {
	return map[string]string{
		"claude-opus":   "xhigh",
		"claude-sonnet": "xhigh",
		"claude-haiku":  "max",
	}
}

// FromTable is the model table's value of a per-model setting for a model,
// and whether the table has one, for luma-hud set to say where a value
// comes from.
func FromTable(key, model string) (string, bool) {
	if key != "effort_expensive_from" {
		return "", false
	}
	return longestPrefix(model, efforts())
}
