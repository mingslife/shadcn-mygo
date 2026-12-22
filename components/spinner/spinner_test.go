package spinner

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// inkCenter finds the centroid of the arc's pixels — anything away from the
// white page and the faint anti-aliasing — in the image.
func inkCenter(img *image.RGBA) (float32, float32) {
	var sx, sy, n float32
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			px := img.RGBAAt(x, y)
			if int(px.R)+int(px.G)+int(px.B) < 600 {
				sx += float32(x)
				sy += float32(y)
				n++
			}
		}
	}
	if n == 0 {
		return 0, 0
	}
	return sx / n, sy / n
}

func TestSpinRotatesForever(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Spinner().Style(s.FontSize(48))
		})
	}, 320, 200)
	x0, y0 := inkCenter(tt.Image())
	// Quarter turn: the arc's ink centroid must move.
	tt.Advance(250 * time.Millisecond)
	x1, y1 := inkCenter(tt.Image())
	if abs(x1-x0)+abs(y1-y0) < 2 {
		t.Fatalf("arc did not rotate: (%v,%v) -> (%v,%v)", x0, y0, x1, y1)
	}
	// Well past the first cycle: still rotating, not settled.
	tt.Advance(2*time.Second + 250*time.Millisecond)
	x2, y2 := inkCenter(tt.Image())
	// Same phase as the quarter turn (2.5 cycles), different from rest.
	if abs(x2-x0)+abs(y2-y0) < 2 {
		t.Errorf("rotation stopped after first cycle: (%v,%v) -> (%v,%v)", x0, y0, x2, y2)
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
