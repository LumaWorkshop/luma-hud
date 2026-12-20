// Package skills holds the agent skills Luma HUD installs, built into the
// program so an installed skill always matches the version that wrote it
// (docs/design/agent-interface/research.md, Installing the skill).
package skills

import (
	"embed"
	"io/fs"
)

//go:embed hud
var files embed.FS

// Hud is the hud skill's files, rooted at its folder: SKILL.md and the
// files it points to.
func Hud() fs.FS {
	sub, err := fs.Sub(files, "hud")
	if err != nil {
		panic(err) // the folder is built in; this cannot happen
	}
	return sub
}
