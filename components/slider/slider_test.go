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

// Multi moves the thumb nearest the press and keeps it between its
// neighbors.
func TestMultiNearestThumbAndClamp(t *testing.T) {
	values := []float64{10, 20, 70}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Multi(c, &values, 0, 100, Props{Step: 10, Title: "Levels"}).Width(320)
		})
	}, 400, 200)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "Levels")
	if !ok {
		t.Fatal("no slider named Levels")
	}
	b := info.Bounds
	// Press near the last thumb (70%), drag it to ~90%.
	x := b.X + b.W*0.70
	tt.Press(x, b.Y+b.H/2)
	tt.Move(b.X+b.W*0.90, b.Y+b.H/2)
	tt.Release(b.X+b.W*0.90, b.Y+b.H/2)
	if values[2] < 85 || values[2] > 95 {
		t.Errorf("last thumb = %v, want ≈90", values[2])
	}
	if values[0] != 10 || values[1] != 20 {
		t.Errorf("other thumbs moved: %v", values)
	}
	// Drag the middle thumb past its right neighbor: it clamps to it.
	tt.Press(b.X+b.W*0.20, b.Y+b.H/2)
	tt.Move(b.X+b.W*0.99, b.Y+b.H/2)
	tt.Release(b.X+b.W*0.99, b.Y+b.H/2)
	if values[1] > values[2] {
		t.Errorf("middle thumb %v crossed right neighbor %v", values[1], values[2])
	}
}

// A vertical slider sets its value from the press height, lo at the bottom.
func TestVerticalPress(t *testing.T) {
	value := 0.0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Slider(c, &value, 0, 100, Props{Vertical: true, Title: "Level"}).Height(160)
		})
	}, 320, 240)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Level")
	if !ok {
		t.Fatal("no slider named Level")
	}
	b := info.Bounds
	// Press at 25% down from the top: value ≈75.
	tt.Press(b.X+b.W/2, b.Y+b.H*0.25)
	tt.Release(b.X+b.W/2, b.Y+b.H*0.25)
	if value < 70 || value > 80 {
		t.Errorf("value = %v, want ≈75", value)
	}
}

// Step snaps the dragged value to its multiples.
func TestStepSnaps(t *testing.T) {
	value := 0.0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Slider(c, &value, 0, 100, Props{Step: 5, Title: "Volume"}).Width(240)
		})
	}, 320, 200)
	info, _ := tt.AccessByRole(ui.RoleSlider, "Volume")
	b := info.Bounds
	tt.Press(b.X+b.W*0.63, b.Y+b.H/2)
	tt.Release(b.X+b.W*0.63, b.Y+b.H/2)
	if value != 65 && value != 60 {
		t.Errorf("value = %v, want a multiple of 5 near 63", value)
	}
}
