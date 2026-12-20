package segment

import (
	"regexp"
	"slices"
	"strings"
)

// Model is group.model: the model's name, required, and its effort
// (docs/design/segment-groups/model/design.md).
func Model(set Settings) Group {
	return Group{
		Name:          "group.model",
		DesignVersion: 1,
		Segments:      []Segment{modelName(), modelEffort(set)},
	}
}

// modelName is the model's name, never blank: "Unknown Model" with neither
// a display name nor a model id.
func modelName() Segment {
	return Segment{
		Name:      "model.name",
		Label:     "model",
		About:     "The Claude model this session is using.",
		Required:  true,
		ColorWhen: []string{},
		Render: func(in Input) Output {
			s := in.Snapshot
			switch {
			case s.Model != "":
				return Output{Text: s.Model}
			case nameFromKey(s.ModelKey) != "":
				return Output{Text: nameFromKey(s.ModelKey)}
			}
			return Output{Text: "Unknown Model", Unknown: true}
		},
	}
}

// keyName finds the family and version in a model's name, such as
// "claude-opus-4-5".
var keyName = regexp.MustCompile(`^claude-([a-z]+)-(\d+)(?:-(\d{1,2}))?$`)

// nameFromKey is a model's name from its id alone, as "Opus 4.5" from
// "claude-opus-4-5"; empty when it is not a Claude model's.
func nameFromKey(key string) string {
	m := keyName.FindStringSubmatch(key)
	if m == nil {
		return ""
	}
	name := strings.ToUpper(m[1][:1]) + m[1][1:] + " " + m[2]
	if m[3] != "" {
		name += "." + m[3]
	}
	return name
}

// Efforts are the effort levels, least first.
func Efforts() []string { return []string{"low", "medium", "high", "xhigh", "max"} }

// modelEffort is the effort, in parentheses, hidden when unknown. Expensive
// is true from the model's effort_expensive_from on; it never colors.
func modelEffort(set Settings) Segment {
	return Segment{
		Name:  "model.effort",
		Label: "effort",
		About: "How hard the model thinks before it answers: more effort is slower, and uses more of your limits or costs more.",
		Show:  Always,
		Conditions: []Condition{
			{Name: "expensive", Label: "expensive effort", About: "The effort is at or above the level set as expensive for this model.", Tag: TagSituational, Ticked: true},
		},
		Render: func(in Input) Output {
			effort := in.Snapshot.Effort
			if effort == "" {
				return Output{}
			}
			out := Output{Text: "(" + effort + ")"}
			if set.ExpensiveFrom != nil {
				at, from := slices.Index(Efforts(), effort), slices.Index(Efforts(), set.ExpensiveFrom(in.Snapshot.ModelKey))
				if at >= 0 && from >= 0 && at >= from {
					out.True = []string{"expensive"}
				}
			}
			return out
		},
	}
}
