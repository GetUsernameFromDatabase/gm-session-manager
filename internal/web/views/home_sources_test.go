package views

import (
	"context"
	"testing"
)

func TestSourceOrigin(t *testing.T) {
	t.Parallel()
	home := WithHomeSources(t.Context(), []string{"homebook"})
	tests := []struct {
		name               string
		ctx                context.Context
		key                string
		wantHome, wantFrom bool
	}{
		{"added at home", home, "homebook", true, false},
		{"from the table", home, "tablebook", false, true},
		{"homebrew is neither", home, "homebrew", false, false},
		{"no set (the table)", t.Context(), "tablebook", false, false},
	}
	for _, tc := range tests {
		if got := homeSource(tc.ctx, tc.key); got != tc.wantHome {
			t.Errorf("%s: homeSource = %v", tc.name, got)
		}
		if got := fromTable(tc.ctx, tc.key); got != tc.wantFrom {
			t.Errorf("%s: fromTable = %v", tc.name, got)
		}
	}
}
