package chart

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var months = []string{"Jan", "Feb", "Mar", "Apr"}

func series() []Series {
	tk := theme.Light()
	return []Series{
		{Label: "Desktop", Color: tk.Chart[0], Values: []float64{186, 305, 237, 73}},
		{Label: "Mobile", Color: tk.Chart[1], Values: []float64{80, 200, 120, 190}},
	}
}

// The bar plot draws its axis labels and paints its series colors.
func TestBarDraws(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			Bar(months, series(), Props{Grid: true, Axis: true})
		})
	}, 480, 300)
	// No y-axis value labels, as the docs' CartesianGrid demos.
	for _, want := range []string{"Jan", "Apr"} {
		if !tt.HasText(want) {
			t.Errorf("axis label %q is not drawn", want)
		}
	}
	if !paintsColor(tt, theme.Light().Chart[0]) {
		t.Error("the first series' color is not painted")
	}
}

// The area plot strokes its lines and fills under them.
func TestAreaDraws(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			Area(months, series(), Props{Grid: true, Axis: true})
		})
	}, 480, 300)
	if !tt.HasText("Feb") {
		t.Error("the labels are not drawn")
	}
	if !paintsColor(tt, theme.Light().Chart[1]) {
		t.Error("the second series' line is not painted")
	}
}

// The donut paints every share and shows its center text.
func TestDonutDraws(t *testing.T) {
	tk := theme.Light()
	slices := []Slice{
		{Label: "Chrome", Value: 275, Color: tk.Chart[0]},
		{Label: "Safari", Value: 200, Color: tk.Chart[1]},
		{Label: "Firefox", Value: 187, Color: tk.Chart[2]},
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Donut(slices, "662", "Visitors")
		})
	}, 320, 300)
	if !tt.HasText("662") || !tt.HasText("Visitors") {
		t.Fatal("the center text is not drawn")
	}
	for i, s := range slices {
		if !paintsColor(tt, s.Color) {
			t.Errorf("share %d (%s) is not painted", i, s.Label)
		}
	}
}

// paintsColor reports whether some pixel is close to c.
func paintsColor(tt *ui.Tester, c style.Color) bool {
	img := tt.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			p := img.RGBAAt(x, y)
			if near(p.R, c.R) && near(p.G, c.G) && near(p.B, c.B) && p.A > 200 {
				return true
			}
		}
	}
	return false
}

func near(a, b uint8) bool {
	d := int(a) - int(b)
	return d > -12 && d < 12
}
