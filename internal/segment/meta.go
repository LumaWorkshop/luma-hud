package segment

// MetaOverview is group.meta_overview: the view in effect, and a mark for
// its unsaved changes, on a line of its own; off by default
// (docs/design/segment-groups/meta_overview/design.md).
func MetaOverview(set Settings) Group {
	return Group{
		Name:          "group.meta_overview",
		DesignVersion: 1,
		Segments: []Segment{
			worded(metaViewLabel(), "view label", "Says the name after it is the view in effect: view:, or session: when it was loaded for this session only."),
			worded(metaView(set), "view", "The view your status line is on: your saved settings, or a preset, a view built into Luma HUD."),
			worded(metaViewUnsaved(), "unsaved changes", "A * after the view when it has changes not saved to it."),
		},
		Joins: []Join{
			{After: "meta.view_label", Before: "meta.view", Text: " "},
			{After: "meta.view", Before: "meta.view_unsaved", Text: ""},
		},
		StartsNewLine: true,
	}
}

func metaViewLabel() Segment {
	return Segment{
		Name:      "meta.view_label",
		Show:      Always,
		ColorWhen: []string{},
		With:      "meta.view",
		Render: func(in Input) Output {
			if in.View.Name == "" {
				return Output{}
			}
			if in.View.Session {
				return Output{Text: "session:"}
			}
			return Output{Text: "view:"}
		},
	}
}

// metaView is the view's name, off by default; set to auto, it shows only
// with unsaved changes.
func metaView(set Settings) Segment {
	return Segment{
		Name: "meta.view",
		Show: Never,
		Conditions: []Condition{
			{Name: "unsaved_changes", Label: "unsaved changes", About: "The view has changes not saved to it.", Tag: TagSituational, Ticked: true},
		},
		ColorWhen: []string{},
		Render: func(in Input) Output {
			if in.View.Name == "" {
				return Output{}
			}
			out := Output{Text: in.View.Name, Shrink: &Shrink{Max: set.MetaViewMaxLength, Min: 8, KeepStart: true}}
			if in.View.Unsaved {
				out.True = []string{"unsaved_changes"}
			}
			return out
		},
	}
}

func metaViewUnsaved() Segment {
	return Segment{
		Name:      "meta.view_unsaved",
		Show:      Always,
		ColorWhen: []string{},
		With:      "meta.view",
		Render: func(in Input) Output {
			if !in.View.Unsaved {
				return Output{}
			}
			return Output{Text: "*"}
		},
	}
}
