package collect_test

import (
	"testing"

	"github.com/lumaworkshop/luma-hud/internal/collect"
	"github.com/lumaworkshop/luma-hud/internal/snapshot"
)

// TestCompactionWindow checks the auto-compact window, worked out from a
// rounded share, stays the window it really is.
func TestCompactionWindow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		tokens  int
		percent float64
		model   int // the model's full window, as sent
		set     int // CLAUDE_CODE_AUTO_COMPACT_WINDOW, 0 when unset
		want    int
	}{
		{"20K of 400K, exact", 20_000, 5, 1_000_000, 0, 400_000},
		{"21K of 400K, sent as 5%", 21_000, 5, 1_000_000, 0, 400_000},
		{"23K of 400K, sent as 6%", 23_000, 6, 1_000_000, 0, 400_000},
		{"170K of 400K, sent as 42%", 170_000, 42, 1_000_000, 0, 400_000},
		{"340K of 400K, late", 340_000, 85, 1_000_000, 0, 400_000},
		{"a 1M window, set", 150_000, 15, 1_000_000, 0, 1_000_000},
		{"a 200K model", 84_000, 42, 200_000, 0, 200_000},
		{"a 200K model never takes 400K", 21_000, 10, 200_000, 0, 200_000},
		{"600K, set in the environment", 130_000, 22, 1_000_000, 600_000, 600_000},
		{"700K, set some other way: worked out", 210_000, 30, 1_000_000, 0, 700_000},
		{"a share with decimals", 21_000, 5.25, 1_000_000, 0, 400_000},
		{"early, 200K and 400K tie: 400K, the default", 3_000, 1, 1_000_000, 0, 400_000},
		{"near the end of a 200K model", 199_000, 99.6, 200_000, 0, 200_000},
	}
	for _, tt := range tests {
		c := snapshot.Context{Known: true, Tokens: tt.tokens, UsedPercent: tt.percent, WindowSize: tt.model}
		got := collect.CompactionOf(c, tt.set)
		if !got.Known || got.Window != tt.want {
			t.Errorf("%s: got %+v, want window %d", tt.name, got, tt.want)
		}
		if left := tt.want - collect.CompactBuffer - tt.tokens; got.Known && got.Left != left {
			t.Errorf("%s: left %d, want %d", tt.name, got.Left, left)
		}
	}
}

func TestCompactionUnknown(t *testing.T) {
	t.Parallel()
	for _, c := range []snapshot.Context{
		{},
		{Known: true, Tokens: 0, UsedPercent: 0},
		{Known: true, Tokens: 20_000, UsedPercent: 0},
	} {
		if got := collect.CompactionOf(c, 0); got.Known {
			t.Errorf("%+v: got %+v", c, got)
		}
	}
}
