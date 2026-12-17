package claudecode

import "testing"

func TestCommandFor(t *testing.T) {
	t.Parallel()
	const home = "/Users/jdoe"
	tests := []struct{ path, want string }{
		{"/Users/jdoe/go/bin/luma-hud", "$HOME/go/bin/luma-hud render"},
		{"/Users/jdoe/my tools/luma-hud", `"$HOME/my tools/luma-hud" render`},
		{"/Users/jdoe/odd$dir/luma-hud", `"$HOME/odd\$dir/luma-hud" render`},
		{"/opt/homebrew/bin/luma-hud", "/opt/homebrew/bin/luma-hud render"},
		{"/Users/jdoeother/luma-hud", "/Users/jdoeother/luma-hud render"},
	}
	for _, tt := range tests {
		if got := CommandFor(tt.path, home); got != tt.want {
			t.Errorf("CommandFor(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestExecutableOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		command, want string
		ours          bool
	}{
		{"luma-hud render", "luma-hud", true},
		{"~/go/bin/luma-hud render", "~/go/bin/luma-hud", true},
		{`"$HOME/my tools/luma-hud" render`, "$HOME/my tools/luma-hud", true},
		{"~/bin/other.sh", "", false},
		{WithFallback("$HOME/.local/bin/luma-hud render"), "$HOME/.local/bin/luma-hud", true},
		{"luma-hud render 2>/dev/null || bash ~/.claude/statusline.sh", "luma-hud", true},
		{"bash ~/.claude/statusline.sh || luma-hud render", "", false},
		{"luma-hud", "", false},
	}
	for _, tt := range tests {
		got, ours := ExecutableOf(OurStatusLine(tt.command))
		if got != tt.want || ours != tt.ours {
			t.Errorf("ExecutableOf(%q) = %q, %v", tt.command, got, ours)
		}
	}
}
