package contextcard

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestContextUsagePopover(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Context(open, Usage{
			UsedTokens:    64000,
			MaxTokens:     128000,
			InputTokens:   50000,
			OutputTokens:  14000,
			EstimatedCost: "$0.18",
		})
	}, 420, 260)
	if !tt.HasText("50% · 64.0k/128.0k") || !tt.HasText("$0.18") {
		t.Fatal("context card details missing")
	}
}
