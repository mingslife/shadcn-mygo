package bubble

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The reaction chip is right-3 of the bubble (12), a 24-high muted pill
// (py-0.5 around the 20 line), shifted three quarters of its height past
// the bottom edge: the pill's text ends 18 from the bubble's right and 16
// past its bottom.
func TestReactionChipPlacement(t *testing.T) {
	var b ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(480), s.Padding(16)).Children(func() {
			b = Bubble(Props{Variant: Muted, Reactions: "👍"}, "Hello there")
		})
	}, 480, 200)
	r := b.LayoutBounds()
	chip, ok := tt.Find("👍")
	if !ok {
		t.Fatal("the reaction chip is not drawn")
	}
	if off := r.X + r.W - (chip.X + chip.W); math.Abs(float64(off-18)) > 0.5 {
		t.Errorf("chip text ends %v from the bubble's right, want 18", off)
	}
	if off := chip.Y + chip.H - (r.Y + r.H); math.Abs(float64(off-16)) > 0.5 {
		t.Errorf("chip text ends %v past the bubble's bottom, want 16", off)
	}
}
