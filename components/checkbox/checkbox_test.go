package checkbox

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickTogglesAndPaintsPrimary(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Checkbox(checked, Props{Title: "Accept"})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept")
	if !ok {
		t.Fatal("no checkbox named Accept")
	}
	b := info.Bounds
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(time.Second)
	if !checked.Get() {
		t.Fatal("click did not toggle")
	}
	img := tt.Image()
	s := float32(img.Bounds().Dx()) / 320
	px := img.RGBAAt(int((b.X+2)*s), int((b.Y+b.H-2)*s))
	got := style.RGB(px.R, px.G, px.B)
	want := theme.Light().Primary
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -20 && v <= 20 }
	if !d(got.R, want.R) || !d(got.G, want.G) || !d(got.B, want.B) {
		t.Errorf("checked fill = %+v, want Primary %+v", got, want)
	}
}

func TestLabelClickToggles(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			With(checked, LabelProps{
				Label:       "Accept terms",
				Description: "By clicking you agree.",
			}, Props{})
		})
	}, 320, 200)
	r, ok := tt.Find("Accept terms")
	if !ok {
		t.Fatal("no label")
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	if !checked.Get() {
		t.Fatal("label click did not toggle")
	}
}

func TestCardClickToggles(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			With(checked, LabelProps{
				Label:       "Enable notifications",
				Description: "You can change this at any time.",
				Card:        true,
			}, Props{})
		})
	}, 360, 200)
	r, ok := tt.Find("You can change this at any time.")
	if !ok {
		t.Fatal("no description")
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	if !checked.Get() {
		t.Fatal("card click did not toggle")
	}
}
