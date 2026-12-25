package direction

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A provider lays its content out the way it is told, whatever the window's
// direction, and the elements inside read it.
func TestProvider(t *testing.T) {
	seen := ui.LeftToRight
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			// Row 1: the window's own direction.
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Text("left")
				ui.Text("right")
			})
			// Row 2: right to left, in the same window.
			Provider(RightToLeft, func() {
				seen = Of()
				ui.Row().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
					ui.Text("first")
					ui.Text("second")
				})
			})
		})
	}, 400, 200)
	if seen != ui.RightToLeft {
		t.Errorf("Of inside the provider is %v, want RightToLeft", seen)
	}
	if !tt.HasText("first") || !tt.HasText("second") {
		t.Fatal("the provider's content is not drawn")
	}
	first, _ := tt.Find("first")
	second, _ := tt.Find("second")
	// Right to left, the first element sits at the right end.
	if second.X >= first.X {
		t.Errorf("in right to left the second is at x=%v, not left of the first at x=%v",
			second.X, first.X)
	}
}

// Outside a provider, the elements go the window's way.
func TestWindowDirection(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			if RTL() {
				t.Error("the window is right to left by default")
			}
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Text("a")
				ui.Text("b")
			})
		})
	}, 400, 200)
	a, _ := tt.Find("a")
	b, _ := tt.Find("b")
	if b.X <= a.X {
		t.Errorf("left to right, b is at x=%v, not right of a at x=%v", b.X, a.X)
	}
}
