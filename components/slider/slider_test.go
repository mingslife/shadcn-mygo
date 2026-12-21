package slider

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestDragSetsValue(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Slider(value, 0, 100, Props{Title: "Volume"}).Style(s.Width(240))
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("no slider named Volume")
	}
	b := info.Bounds
	// Press at 75% across the inner track.
	x := b.X + thumb/2 + (b.W-thumb)*0.75
	tt.Press(ui.Point{X: x, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: x, Y: b.Y + b.H/2})
	if value.Get() < 70 || value.Get() > 80 {
		t.Errorf("value = %v, want ≈75", value.Get())
	}
}
