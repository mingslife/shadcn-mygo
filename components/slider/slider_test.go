package slider

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestDragSetsValue(t *testing.T) {
	value := 0.0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Slider(c, &value, 0, 100, Props{Title: "Volume"}).Width(240)
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("no slider named Volume")
	}
	b := info.Bounds
	// Press at 75% across the track, which spans the full width.
	x := b.X + b.W*0.75
	tt.Press(x, b.Y+b.H/2)
	tt.Release(x, b.Y+b.H/2)
	if value < 70 || value > 80 {
		t.Errorf("value = %v, want ≈75", value)
	}
}
