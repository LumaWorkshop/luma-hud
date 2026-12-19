package claudecode

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// raw mirrors the fields Luma HUD reads from Claude Code's harness snapshot.
// Pointers tell a field that is absent or null from one that is zero.
type raw struct {
	SessionID string `json:"session_id"`
	Model     *struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Effort *struct {
		Level string `json:"level"`
	} `json:"effort"`
	ContextWindow *struct {
		UsedPercentage    *float64 `json:"used_percentage"`
		TotalInputTokens  int      `json:"total_input_tokens"`
		ContextWindowSize int      `json:"context_window_size"`
	} `json:"context_window"`
	RateLimits *struct {
		FiveHour *struct {
			UsedPercentage float64 `json:"used_percentage"`
			ResetsAt       int64   `json:"resets_at"`
		} `json:"five_hour"`
		SevenDay *struct {
			UsedPercentage float64 `json:"used_percentage"`
			ResetsAt       int64   `json:"resets_at"`
		} `json:"seven_day"`
	} `json:"rate_limits"`
	Cost *struct {
		TotalCostUSD *float64 `json:"total_cost_usd"`
	} `json:"cost"`
	Workspace *struct {
		CurrentDir string `json:"current_dir"`
	} `json:"workspace"`
	Cwd string `json:"cwd"`
}

// errEmpty means the harness sent nothing.
var errEmpty = errors.New("the harness snapshot is empty")

// Parse reads one harness snapshot from Claude Code and returns the
// normalized snapshot.
func Parse(r io.Reader) (snapshot.Snapshot, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("reading the harness snapshot: %w", err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return snapshot.Snapshot{}, errEmpty
	}
	var in raw
	if err := json.Unmarshal(data, &in); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("decoding the harness snapshot: %w", err)
	}

	out := snapshot.Snapshot{SessionID: in.SessionID}
	if in.Model != nil {
		out.Model = modelName(in.Model.DisplayName, in.Model.ID)
		out.ModelKey = modelKey(in.Model.ID)
	}
	if in.Effort != nil {
		out.Effort = in.Effort.Level
	}
	if cw := in.ContextWindow; cw != nil && cw.UsedPercentage != nil {
		out.Context = snapshot.Context{
			Known:       true,
			UsedPercent: *cw.UsedPercentage,
			Tokens:      cw.TotalInputTokens,
			WindowSize:  cw.ContextWindowSize,
		}
	}
	if rl := in.RateLimits; rl != nil && (rl.FiveHour != nil || rl.SevenDay != nil) {
		out.UsageWindows = true
	}
	if rl := in.RateLimits; rl != nil && rl.FiveHour != nil {
		out.FiveHour = window(rl.FiveHour.UsedPercentage, rl.FiveHour.ResetsAt)
	}
	if rl := in.RateLimits; rl != nil && rl.SevenDay != nil {
		out.SevenDay = window(rl.SevenDay.UsedPercentage, rl.SevenDay.ResetsAt)
	}
	out.Dir = in.Cwd
	if in.Workspace != nil && in.Workspace.CurrentDir != "" {
		out.Dir = in.Workspace.CurrentDir
	}
	if in.Cost != nil && in.Cost.TotalCostUSD != nil {
		out.Cost = &snapshot.Cost{USD: *in.Cost.TotalCostUSD}
	}
	return out, nil
}

// window is a usage window; a reset time of zero is unknown.
func window(used float64, resetsAt int64) *snapshot.Window {
	w := &snapshot.Window{UsedPercent: used}
	if resetsAt > 0 {
		w.ResetsAt = time.Unix(resetsAt, 0)
	}
	return w
}

// modelVersion finds the version in a model id such as "claude-opus-5-5" or
// "claude-sonnet-4-5-20250929".
var modelVersion = regexp.MustCompile(`^claude-[a-z]+-(\d+)-(\d{1,2})(?:-|$)`)

// modelName is the display name without a "Claude " prefix, with the version
// from the model id added when the display name carries none.
func modelName(display, id string) string {
	name := strings.TrimSpace(strings.TrimPrefix(display, "Claude "))
	if name == "" || strings.ContainsAny(name, "0123456789") {
		return name
	}
	if m := modelVersion.FindStringSubmatch(modelKey(id)); m != nil {
		return name + " " + m[1] + "." + m[2]
	}
	return name
}

// modelKey is a model id as Luma HUD names the model, whichever way it
// was reached: lowercase, without the routing prefix a gateway or cloud
// adds, without date and build suffixes, with dots as hyphens. So
// "us.anthropic.claude-sonnet-4-5-20250929-v1:0" and
// "claude-sonnet-4-5@20250929" are both "claude-sonnet-4-5".
func modelKey(id string) string {
	k := strings.ToLower(strings.TrimSpace(id))
	k = modelSuffix.ReplaceAllString(k, "")
	k = k[strings.LastIndex(k, "/")+1:]
	k = modelRoute.ReplaceAllString(k, "")
	for {
		trimmed := modelBuild.ReplaceAllString(k, "")
		if trimmed == k {
			break
		}
		k = trimmed
	}
	return strings.ReplaceAll(k, ".", "-")
}

var (
	// modelSuffix is a context-size mark, such as "[1m]".
	modelSuffix = regexp.MustCompile(`\[[^\]]*\]$`)
	// modelRoute is Bedrock's region or profile and provider, such as
	// "us.anthropic." or "global.anthropic.".
	modelRoute = regexp.MustCompile(`^(?:[a-z-]+\.)?(?:anthropic|amazon|meta|mistral|cohere|deepseek|openai|qwen)\.`)
	// modelBuild is a date or build at the end: "-20250929", "@20250929",
	// "-v1:0", "-v2".
	modelBuild = regexp.MustCompile(`(?:[-@]\d{8}|-v\d+(?::\d+)?)$`)
)
