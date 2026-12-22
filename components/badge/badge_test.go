package badge

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestDefaultPaintsPrimary(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Badge("New", Props{})
		})
	}, 320, 200)
	img := tt.Image()
	// Find the darkest pixel: the primary fill on a white page.
	var got style.Color
	min := 255 * 3
	for y := 0; y < img.Bounds().Dy(); y += 2 {
		for x := 0; x < img.Bounds().Dx(); x += 2 {
			px := img.RGBAAt(x, y)
			if s := int(px.R) + int(px.G) + int(px.B); s < min {
				min = s
				got = style.RGB(px.R, px.G, px.B)
			}
		}
	}
	want := theme.Light().Primary
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -4 && v <= 4 }
	if !d(got.R, want.R) || !d(got.G, want.G) || !d(got.B, want.B) {
		t.Errorf("badge fill = %+v, want Primary %+v", got, want)
	}
}
