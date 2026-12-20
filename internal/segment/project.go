package segment

import (
	"path/filepath"
	"strings"
)

// ProjectOverview is group.project_overview: the folder the session started
// in (docs/design/segment-groups/project_overview/design.md).
func ProjectOverview(set Settings) Group {
	return Group{
		Name:          "group.project_overview",
		DesignVersion: 1,
		Segments:      []Segment{projectFolderName(set)},
		Backfill:      true,
	}
}

// projectFolderName is the last part of the folder the session started in,
// with a slash after it when asked; hidden when the harness sent none. A
// long one is cut keeping its end, which tells worktrees apart.
func projectFolderName(set Settings) Segment {
	return Segment{
		Name:  "project.folder_name",
		Label: "project folder",
		About: "The name of the folder this session started in, which tells sessions apart.",
		Show:  Always,
		Render: func(in Input) Output {
			name := folderName(in.Snapshot.ProjectDir)
			if name == "" {
				return Output{}
			}
			if set.ProjectTrailingSlash {
				name += "/"
			}
			return Output{Text: name, Shrink: &Shrink{Max: set.ProjectMaxLength, Min: 8}}
		},
	}
}

// folderName is a folder's last part, whether written with a slash at the
// end or not; empty for none, or for the root.
func folderName(dir string) string {
	dir = strings.TrimRight(dir, "/\\")
	if dir == "" {
		return ""
	}
	return filepath.Base(dir)
}
