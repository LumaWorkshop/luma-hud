package snapshot

import "time"

// Snapshot is the normalized snapshot for one update. A zero or nil field is
// a value the harness did not supply: segments hide what they cannot read
// rather than guess it.
type Snapshot struct {
	// Model is the model's name with its version, such as "Opus 5.5".
	Model string
	// ModelKey is the model's name as Luma HUD looks it up: its id
	// normalized, the same however the model was reached, such as
	// "claude-opus-5-5"; empty when the harness sent no id.
	ModelKey string
	// Effort is the reasoning effort, such as "high", or empty.
	Effort string
	// Context is how full the context window is.
	Context Context
	// FiveHour is the five-hour usage window, nil when the harness sent none.
	// That happens for a moment when the window resets, not only on accounts
	// without usage windows.
	FiveHour *Window
	// SevenDay is the seven-day usage window, nil when the harness sent none.
	SevenDay *Window
	// UsageWindows is true when the harness reported any usage window, five-
	// hour or seven-day: a subscription account, for which session cost is
	// not the bill.
	UsageWindows bool
	// Cost is the session's cost, nil when unknown.
	Cost *Cost
	// SessionID identifies the session.
	SessionID string
	// Dir is the folder the session is working in, where Git is read; empty
	// when the harness sent none.
	Dir string
	// ProjectDir is the folder the session started in, the project; empty
	// when the harness sent none.
	ProjectDir string
	// Transcript is the file holding the session's conversation; empty when
	// the harness sent none. Once it is gone, the session cannot be resumed.
	Transcript string
}

// Context is how full the context window is.
type Context struct {
	// Known is false when the harness has not reported context used yet.
	Known bool
	// UsedPercent is context used as a share of the auto-compact window, 0
	// to 100, as the harness reports it.
	UsedPercent float64
	// Tokens is the input tokens of the last response.
	Tokens int
	// WindowSize is the model's full context window in tokens.
	WindowSize int
}

// Window is one usage window.
type Window struct {
	// UsedPercent is the share of the window used, 0 to 100.
	UsedPercent float64
	// ResetsAt is when the window resets; zero when unknown.
	ResetsAt time.Time
}

// Cost is what the session has cost, as the harness reports it.
type Cost struct {
	USD float64
}
