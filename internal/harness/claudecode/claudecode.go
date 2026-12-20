package claudecode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// The fields Luma HUD reads from Claude Code's harness snapshot, each read
// on its own, so a field of the wrong type drops only what it feeds. Pointers
// tell a field that is absent or null from one that is zero.
type (
	rawModel struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	}
	rawEffort struct {
		Level string `json:"level"`
	}
	rawContext struct {
		UsedPercentage    *float64 `json:"used_percentage"`
		TotalInputTokens  *int     `json:"total_input_tokens"`
		ContextWindowSize int      `json:"context_window_size"`
	}
	rawWindow struct {
		UsedPercentage *float64 `json:"used_percentage"`
		ResetsAt       int64    `json:"resets_at"`
	}
	rawCost struct {
		TotalCostUSD *float64 `json:"total_cost_usd"`
	}
	rawWorkspace struct {
		CurrentDir string `json:"current_dir"`
		ProjectDir string `json:"project_dir"`
	}
)

// readField decodes one field into v, and reports whether it was there and read.
func readField(fields map[string]json.RawMessage, name string, v any) bool {
	data, ok := fields[name]
	return ok && json.Unmarshal(data, v) == nil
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
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &fields); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("decoding the harness snapshot: %w", err)
	}

	var out snapshot.Snapshot
	readField(fields, "session_id", &out.SessionID)
	readField(fields, "transcript_path", &out.Transcript)
	var model rawModel
	if readField(fields, "model", &model) {
		out.Model = modelName(strip(model.DisplayName), model.ID)
		out.ModelKey = modelKey(model.ID)
	}
	var effort rawEffort
	if readField(fields, "effort", &effort) {
		out.Effort = effort.Level
	}
	var cw rawContext
	if readField(fields, "context_window", &cw) && cw.UsedPercentage != nil {
		out.Context = snapshot.Context{Known: true, UsedPercent: *cw.UsedPercentage, WindowSize: cw.ContextWindowSize}
		if cw.TotalInputTokens != nil {
			out.Context.Tokens = max(*cw.TotalInputTokens, 0)
		}
	}
	var limits map[string]json.RawMessage
	if readField(fields, "rate_limits", &limits) {
		var five, seven rawWindow
		if readField(limits, "five_hour", &five) {
			out.UsageWindows = true
			out.FiveHour = window(five)
		}
		if readField(limits, "seven_day", &seven) {
			out.UsageWindows = true
			out.SevenDay = window(seven)
		}
	}
	readField(fields, "cwd", &out.Dir)
	var ws rawWorkspace
	if readField(fields, "workspace", &ws) {
		if ws.CurrentDir != "" {
			out.Dir = ws.CurrentDir
		}
		out.ProjectDir = ws.ProjectDir
	}
	var cost rawCost
	if readField(fields, "cost", &cost) && cost.TotalCostUSD != nil {
		out.Cost = &snapshot.Cost{USD: *cost.TotalCostUSD}
	}
	return out, nil
}

// window is a usage window, nil while its share is unknown; a reset time of
// zero is unknown.
func window(w rawWindow) *snapshot.Window {
	if w.UsedPercentage == nil {
		return nil
	}
	out := &snapshot.Window{UsedPercent: *w.UsedPercentage}
	if w.ResetsAt > 0 {
		out.ResetsAt = time.Unix(w.ResetsAt, 0)
	}
	return out
}

// strip turns control characters into spaces, so a display name cannot run
// two words together; the renderer strips what is left (ADR-0019).
func strip(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
}

// modelVersion finds the version in a model id such as "claude-opus-5-5" or
// "claude-sonnet-4-5-20250929".
var modelVersion = regexp.MustCompile(`^claude-[a-z]+-(\d+)(?:-(\d{1,2}))?(?:-|$)`)

// modelName is the display name without a "Claude " prefix, with the version
// from the model id added when the display name carries none.
func modelName(display, id string) string {
	name := strings.TrimSpace(strings.TrimPrefix(display, "Claude "))
	if name == "" || strings.ContainsAny(name, "0123456789") {
		return name
	}
	if m := modelVersion.FindStringSubmatch(modelKey(id)); m != nil {
		if m[2] == "" {
			return name + " " + m[1]
		}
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
