package shimmer

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestShimmerRendersAndAnimates(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		Shimmer("Generating response...", Props{})
	}, 320, 80)
	if !tt.HasText("Generating response...") {
		t.Fatal("shimmer text missing")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
}
