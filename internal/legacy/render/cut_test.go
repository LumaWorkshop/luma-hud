package render

import (
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/legacy/segment"
)

// TestCutKeepingKey checks the branch cut against the examples in
// docs/design/segment-groups/git_overview/research.md, at the 24-column
// stress width.
func TestCutKeepingKey(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, want string }{
		{"add-retry-logic-to-the-webhook-consumer-PAY-4471", "add-retry-l…mer-PAY-4471"},
		{"refactor_the_whole_render_pipeline_LUMA-88", "refactor_th…line_LUMA-88"},
		{"fix-login-redirect-loop-when-session-expires", "fix-login-r…sion-expires"},
		{"update-readme-with-install-steps-for-windows", "update-read…-for-windows"},
		{"LUMA-1234-make-the-gauge-adapt-to-width", "LUMA-1234-m…apt-to-width"},
		{"2026-12-17-holiday-banner-and-promo-codes", "2026-12-17-…-promo-codes"},
		{"wip-do-not-merge-experimental-cache-layer", "wip-do-not-…-cache-layer"},
		{"spike/evaluate-sqlite-vs-bolt-for-state-OPS-12", "spike/evalu…state-OPS-12"},
		{"Jane.Doe/try-a-new-separator-style-today", "Jane.Doe/tr…-style-today"},
		{"users/jdoe/2026/q4/infra-cost-review-FIN-778", "users/jdoe/…view-FIN-778"},
		{"feature/very/deeply/nested/path/for/no/reason", "feature/ver…or/no/reason"},
		{"hotfix-urgent-prod-down-INC-902341-rollback", "…own-INC-902341-rollback"},
		{"please-review-carefully-the-ENG-31337-change-to-the-billing-service", "…ENG-31337…lling-service"},
		{"v2-rewrite-of-the-context-segment-and-gauge", "v2-rewrite-…nt-and-gauge"},
		{"ABC-1-ABC-2-ABC-3-combined-fixes-for-release", "ABC-1-ABC-2…-for-release"},
		{"JIRA-1234-JIRA-1235-two-tickets-one-branch-oops", "JIRA-1234-J…-branch-oops"},
		{"release-candidate-2026.12.17-final-final-v3", "release-can…nal-final-v3"},
		{"merge-upstream-main-into-our-long-running-fork", "merge-upstr…running-fork"},
		{"renderer-perf-improvements-part-3-of-5", "renderer-pe…-part-3-of-5"},
		{"worktree-bright-running-fox-refactor-renderer", "worktree-br…tor-renderer"},
		{"feature/PROJ-4821-add-oauth-login-flow", "feature/PROJ-4821…n-flow"},
		{"claude/project-thread-8jsza4", "claude/proj…hread-8jsza4"},
		{"cursor/brand-click-id-param-9b1a", "cursor/bran…d-param-9b1a"},
		{"dependabot/npm_and_yarn/typescript-eslint/parser-8.19.1", "dependabot/…arser-8.19.1"},
	}
	for _, tt := range tests {
		got := cut(tt.name, segment.Cut{Max: 24, Style: segment.CutMiddleKeepKey})
		if got != tt.want {
			t.Errorf("cut(%q)\n got  %q\n want %q", tt.name, got, tt.want)
		}
	}
}

func TestCutShortTextUnchanged(t *testing.T) {
	t.Parallel()
	if got := cut("main", segment.Cut{Max: 24, Style: segment.CutMiddleKeepKey}); got != "main" {
		t.Errorf("got %q", got)
	}
}

func TestStripRemovesControlCharacters(t *testing.T) {
	t.Parallel()
	if got := strip("main\x1b[31m\x07ok"); got != "main[31mok" {
		t.Errorf("got %q", got)
	}
}

func TestGaugeRoundsDown(t *testing.T) {
	t.Parallel()
	tests := []struct {
		percent float64
		want    string
	}{
		{0, "░░░░░░░░"},
		{42, "▓▓▓░░░░░"},
		{92, "▓▓▓▓▓▓▓░"},
		{100, "▓▓▓▓▓▓▓▓"},
	}
	for _, tt := range tests {
		if got := gauge(tt.percent, 8); got != tt.want {
			t.Errorf("gauge(%v) = %q, want %q", tt.percent, got, tt.want)
		}
	}
}
