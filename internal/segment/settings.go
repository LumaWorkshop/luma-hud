package segment

import "time"

// Settings are the settings about the segments' values, such as a
// condition's number, given when the segments are built. Never whether a
// segment shows, which is the renderer's (ADR-0019).
type Settings struct {
	// ExpensiveFrom is the effort from which a model's effort is expensive:
	// models.<name>.effort_expensive_from, looked up by the model's name.
	ExpensiveFrom func(model string) string
	// WarnMargin and CriticalMargin are context.thresholds.warn_margin and
	// critical_margin: tokens left before compaction.
	WarnMargin, CriticalMargin int
	// GaugeCells is context.gauge.cells.
	GaugeCells int
	// ShownBeforeReset and ShownAfterReset are usage.five_hour's
	// shown_before_reset and shown_after_reset; WarnBeforeReset and
	// WarnAfterReset, its warn_before_reset and warn_after_reset.
	ShownBeforeReset, ShownAfterReset time.Duration
	WarnBeforeReset, WarnAfterReset   time.Duration
	// CostWarnOver and CostCriticalOver are cost.session.warn_over and
	// critical_over, in dollars.
	CostWarnOver, CostCriticalOver float64
	// GitLabelStyle is git.label.style: nerd, symbol or text.
	GitLabelStyle string
	// GitBranchMaxLength is git.branch.max_length, in columns.
	GitBranchMaxLength int
	// GitBehindThreshold and GitAheadThreshold are git.commits_behind's and
	// git.commits_ahead's threshold; GitBehindColorAs and GitAheadColorAs,
	// their color_as: warn, or removed and added.
	GitBehindThreshold, GitAheadThreshold int
	GitBehindColorAs, GitAheadColorAs     string
	// ProjectMaxLength is project.folder_name.max_length, in columns;
	// ProjectTrailingSlash, project.folder_name.trailing_slash.
	ProjectMaxLength int
	// MetaViewMaxLength is meta.view.max_length: the most columns the
	// view's name takes.
	MetaViewMaxLength    int
	ProjectTrailingSlash bool
}
