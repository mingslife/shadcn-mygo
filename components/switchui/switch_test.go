package switchui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickTogglesTrack(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Switch(on, Props{Title: "Airplane Mode"})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Airplane Mode")
	if !ok {
		t.Fatal("no switch named Airplane Mode")
	}
	b := info.Bounds
	if b.W != 32 {
		t.Errorf("track width = %v, want 32", b.W)
	}
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Release(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(time.Second)
	if !on.Get() {
		t.Fatal("click did not toggle")
	}
	img := tt.Image()
	s := float32(img.Bounds().Dx()) / 320
	px := img.RGBAAt(int((b.X+3)*s), int((b.Y+b.H/2)*s))
	got := style.RGB(px.R, px.G, px.B)
	want := theme.Light().Primary
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -2 && v <= 2 }
	if !d(got.R, want.R) || !d(got.G, want.G) || !d(got.B, want.B) {
		t.Errorf("checked track = %+v, want Primary %+v", got, want)
	}
}
