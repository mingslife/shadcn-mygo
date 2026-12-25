package skeleton

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// sample reads the box's center pixel at the current frame.
func sample(tt *ui.Tester) uint8 {
	img := tt.Image()
	return img.RGBAAt(img.Bounds().Dx()/2, img.Bounds().Dy()/2).R
}

func TestPulseCycles(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Skeleton().Style(s.Width(120), s.Height(40))
		})
	}, 320, 200)
	full := sample(tt) // opacity 1: muted (0.97 ≈ 247)
	tt.Advance(time.Second)
	dim := sample(tt) // opacity 0.5 over white: ≈ 251
	if dim <= full {
		t.Fatalf("pulse did not dim: full %d, mid %d", full, dim)
	}
	tt.Advance(time.Second)
	back := sample(tt) // back to full at 2s
	if back > full+2 {
		t.Errorf("pulse did not return: full %d, back %d", full, back)
	}
	tt.Advance(time.Second)
	dim2 := sample(tt) // second cycle at 3s
	if dim2 <= full {
		t.Errorf("pulse did not repeat: full %d, second-cycle mid %d", full, dim2)
	}
}
