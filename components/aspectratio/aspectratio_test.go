package aspectratio

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The box keeps its ratio: its height is its width over the ratio, so a 360
// wide box is 202 tall at 16:9 and 360 at 1:1.
func TestKeepsRatio(t *testing.T) {
	for _, tc := range []struct{ ratio, want float32 }{
		{16.0 / 9.0, 360 * 9 / 16.0},
		{1, 360},
		{9.0 / 16.0, 360 * 16 / 9.0},
	} {
		ratio, want := tc.ratio, tc.want
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(360)).Children(func() {
				Box(ratio, func() {})
			})
		}, 400, 800)
		img := tt.Image()
		// The box is the only thing on the page that is not white.
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		top, bottom, left, right := -1, -1, w, -1
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				p := img.RGBAAt(x, y)
				if p.R > 250 && p.G > 250 && p.B > 250 {
					continue
				}
				if top < 0 {
					top = y
				}
				bottom = y
				if x < left {
					left = x
				}
				if x > right {
					right = x
				}
			}
		}
		if top < 0 {
			t.Fatalf("ratio %v: the box is not drawn", ratio)
		}
		gotW, gotH := float32(right-left+1), float32(bottom-top+1)
		if math.Abs(float64(gotW-360)) > 2 {
			t.Errorf("ratio %v: width %v, want 360", ratio, gotW)
		}
		if math.Abs(float64(gotH-want)) > 2 {
			t.Errorf("ratio %v: height %v, want %v for width %v", ratio, gotH, want, gotW)
		}
	}
}
