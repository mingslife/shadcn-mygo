package radiogroup

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickSelects(t *testing.T) {
	selected := ui.NewSignal("default")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Group(func() {
				Item(selected, "default", "Default", Props{})
				Item(selected, "comfortable", "Comfortable", Props{})
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleRadio, "Comfortable")
	if !ok {
		t.Fatal("no radio named Comfortable")
	}
	b := info.Bounds
	tt.Press(ui.Point{X: b.X + b.W + 40, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: b.X + b.W + 40, Y: b.Y + b.H/2})
	if selected.Get() != "comfortable" {
		t.Errorf("selected = %q, want comfortable", selected.Get())
	}
}
