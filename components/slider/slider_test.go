package slider

import (
	"slices"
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

func TestMultiDragKeepsSelectedThumb(t *testing.T) {
	values := ui.NewSignalFunc([]float64{25, 50}, slices.Equal)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Multi(values, 0, 100, Props{Step: 5, Title: "Range"}).Style(s.Width(200))
		})
	}, 240, 100)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Range")
	if !ok {
		t.Fatal("no range slider")
	}
	if info.Now != 25 || info.Step != 5 {
		t.Fatalf("access value = %v, step = %v", info.Now, info.Step)
	}
	point := func(v float32) ui.Point {
		return ui.Point{X: info.Bounds.X + thumb/2 + (info.Bounds.W-thumb)*v/100, Y: info.Bounds.Y + info.Bounds.H/2}
	}
	tt.PressButton(point(25), 0, 1)
	tt.MoveTo(point(80))
	tt.MoveTo(point(90))
	tt.ReleaseButton(point(90), 0)
	if got := values.Get(); !slices.Equal(got, []float64{90, 90}) {
		t.Fatalf("values after drag = %v, want [90 90]", got)
	}
	tt.MoveTo(point(10))
	if got := values.Get(); !slices.Equal(got, []float64{90, 90}) {
		t.Fatalf("hover changed values: %v", got)
	}
}

func TestMultiPushesNeighborsInBothDirections(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target float32
		want   []float64
	}{
		{"left", 0, []float64{0, 0, 70}},
		{"right", 100, []float64{10, 100, 100}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := ui.NewSignalFunc([]float64{10, 20, 70}, slices.Equal)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					Multi(values, 0, 100, Props{Step: 10, Title: "Stops"}).Style(s.Width(200))
				})
			}, 240, 100)
			info, ok := tt.AccessByRole(ui.RoleSlider, "Stops")
			if !ok {
				t.Fatal("slider not found")
			}
			point := func(v float32) ui.Point {
				return ui.Point{X: info.Bounds.X + thumb/2 + (info.Bounds.W-thumb)*v/100, Y: info.Bounds.Y + info.Bounds.H/2}
			}
			tt.PressButton(point(20), 0, 1)
			tt.MoveTo(point(tc.target))
			tt.ReleaseButton(point(tc.target), 0)
			if got := values.Get(); !slices.Equal(got, tc.want) {
				t.Fatalf("values = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMultiKeyboardAndDisabled(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		values := ui.NewSignalFunc([]float64{25, 50}, slices.Equal)
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				Multi(values, 0, 100, Props{Step: 5, Title: "Range", Disabled: disabled}).Style(s.Width(200))
			})
		}, 240, 100)
		info, ok := tt.AccessByRole(ui.RoleSlider, "Range")
		if !ok || info.Disabled != disabled {
			t.Fatalf("disabled=%v: access info %+v, found %v", disabled, info, ok)
		}
		tt.ClickAt(info.Bounds.Center())
		tt.Key(0, ui.KeyRight)
		if disabled {
			if got := values.Get(); !slices.Equal(got, []float64{25, 50}) {
				t.Fatalf("disabled values changed: %v", got)
			}
		} else if got := values.Get(); !slices.Equal(got, []float64{25, 55}) {
			t.Fatalf("keyboard values = %v, want [25 55]", got)
		}
	}
}
