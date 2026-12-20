package segment

import (
	"strconv"

	"github.com/lumaworkshop/luma-hud/internal/collect"
)

// The label's styles, git.label.style.
const (
	LabelNerd   = "nerd"
	LabelSymbol = "symbol"
	LabelText   = "text"
)

// GitOverview is group.git_overview: a label, off by default; the branch,
// its change mark and (detached); and commits behind and ahead of
// upstream, each an indicator and a count
// (docs/design/segment-groups/git_overview/design.md).
func GitOverview(set Settings) Group {
	labelJoin := " "
	if set.GitLabelStyle == LabelText {
		labelJoin = ""
	}
	return Group{
		Name:          "group.git_overview",
		DesignVersion: 4,
		Segments: []Segment{
			worded(gitLabel(set), "Git label", "A mark before the branch, saying it is Git's."),
			worded(gitBranch(set), "branch", "The Git branch you are on; on a detached HEAD, the tag or commit instead."),
			worded(gitDirty(), "changes", "A * after the branch when there are changes not yet committed; a ? when Git took too long to say."),
			worded(gitDetached(), "detached", "Says you are on a commit, not a branch."),
			worded(gitIndicator("git.commits_behind_indicator", "⇣", "git.commits_behind", behind, set.GitBehindThreshold, set.GitBehindColorAs),
				"behind", "An arrow saying the remote branch has commits you do not have yet."),
			worded(gitCount("git.commits_behind", behind, set.GitBehindThreshold, set.GitBehindColorAs),
				"commits behind", "How many commits the remote branch has that you do not: pull to catch up."),
			worded(gitIndicator("git.commits_ahead_indicator", "⇡", "git.commits_ahead", ahead, set.GitAheadThreshold, set.GitAheadColorAs),
				"ahead", "An arrow saying you have commits not yet pushed."),
			worded(gitCount("git.commits_ahead", ahead, set.GitAheadThreshold, set.GitAheadColorAs),
				"commits ahead", "How many of your commits are not pushed yet."),
		},
		Joins: []Join{
			{After: "git.label", Before: "git.branch", Text: labelJoin},
			{After: "git.branch", Before: "git.dirty", Text: ""},
			{After: "git.commits_behind_indicator", Before: "git.commits_behind", Text: ""},
			{After: "git.commits_behind", Before: "git.commits_ahead_indicator", Text: ""},
			{After: "git.commits_ahead_indicator", Before: "git.commits_ahead", Text: ""},
		},
		NoSeparatorAfter: []string{"group.project_overview"},
		Backfill:         true,
		Drops:            []string{"git.detached", "git.label"},
	}
}

// gitSegment is a Git segment: it needs the repository, and hides outside
// one.
func gitSegment(name string, show Choice, render func(collect.Git) Output) Segment {
	return Segment{
		Name:      name,
		Show:      show,
		ColorWhen: []string{},
		Needs:     []collect.Kind{collect.GitRepo},
		Render: func(in Input) Output {
			if !in.Values.Git.Known {
				return Output{}
			}
			return render(in.Values.Git)
		},
	}
}

// gitLabel is the label before the branch, never by default: the Nerd Font
// branch glyph, ⎇, or git:, as the agent sets git.label.style.
func gitLabel(set Settings) Segment {
	text := "" // nf-dev-git_branch
	switch set.GitLabelStyle {
	case LabelSymbol:
		text = "⎇"
	case LabelText:
		text = "git:"
	}
	s := gitSegment("git.label", Never, func(collect.Git) Output {
		return Output{Text: text}
	})
	s.With = "git.branch"
	return s
}

// branchName is the branch, or on a detached HEAD the tag pointing there,
// else the short commit.
func branchName(g collect.Git) string {
	switch {
	case !g.Detached:
		return g.Branch
	case g.Tag != "":
		return g.Tag
	}
	return g.Commit
}

// gitBranch is the branch, cut by the middle when long, keeping the start
// and the end and never cutting the first Jira-style key; never more than
// git.branch.max_length, and the segment group hides below 8 columns.
func gitBranch(set Settings) Segment {
	return gitSegment("git.branch", Always, func(g collect.Git) Output {
		return Output{Text: branchName(g), Shrink: &Shrink{Max: set.GitBranchMaxLength, Min: 8, KeepKey: true}}
	})
}

// gitDirty is * with changes, staged, modified or untracked, and ? when git
// status missed the deadline: nothing would claim a clean tree.
func gitDirty() Segment {
	s := gitSegment("git.dirty", Always, func(g collect.Git) Output {
		switch g.Dirty {
		case collect.Dirty:
			return Output{Text: "*"}
		case collect.DirtyUnknown:
			return Output{Text: "?"}
		case collect.Clean:
		}
		return Output{}
	})
	s.With = "git.branch"
	return s
}

func gitDetached() Segment {
	s := gitSegment("git.detached", Always, func(g collect.Git) Output {
		if !g.Detached {
			return Output{}
		}
		return Output{Text: "(detached)"}
	})
	s.With = "git.branch"
	return s
}

func behind(g collect.Git) int { return g.Behind }
func ahead(g collect.Git) int  { return g.Ahead }

// commits is a count's output: shown above zero, with upstream, and
// over_threshold above its threshold, colored as color_as says.
func commits(g collect.Git, count func(collect.Git) int, threshold int, colorAs, text string) Output {
	n := count(g)
	if !g.Upstream || n <= 0 {
		return Output{}
	}
	out := Output{Text: text}
	if n > threshold {
		out.True = []string{"over_threshold"}
	}
	if colorAs != ClassWarn {
		out.ClassAs = colorAs
	}
	return out
}

func overThreshold() []Condition {
	return []Condition{{Name: "over_threshold", Label: "over the threshold", About: "More commits than the threshold set.", Tag: TagWarn, Ticked: true}}
}

// gitCount is commits behind or ahead, a count.
func gitCount(name string, count func(collect.Git) int, threshold int, colorAs string) Segment {
	s := gitSegment(name, Always, func(g collect.Git) Output {
		return commits(g, count, threshold, colorAs, strconv.Itoa(count(g)))
	})
	s.Conditions = overThreshold()
	return s
}

// gitIndicator is the arrow before a count, shown with it and taking its
// condition: amber by default past the threshold, the smallest thing that
// says it (principle 3).
func gitIndicator(name, arrow, count string, n func(collect.Git) int, threshold int, colorAs string) Segment {
	s := gitSegment(name, Always, func(g collect.Git) Output {
		return commits(g, n, threshold, colorAs, arrow)
	})
	s.Conditions = overThreshold()
	s.ColorWhen = []string{ColorWarn}
	s.With = count
	return s
}
