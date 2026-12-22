package switchui

import (
	"fmt"
	"math"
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
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(time.Second)
	if !on.Peek() {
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

func TestThumbInsets(t *testing.T) {
	for _, size := range []Size{Default, Small} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			for _, on := range []bool{false, true} {
				t.Run(fmt.Sprintf("size=%d/direction=%d/on=%v", size, direction, on), func(t *testing.T) {
					tokens := theme.Dark()
					onSig := ui.NewSignal(on)
					tt := ui.NewTester(func() {
						theme.Apply()
						theme.WithTokens(tokens, func() {
							ui.Column().Direction(direction).Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Background(tokens.Background)).Children(func() {
								Switch(onSig, Props{Size: size, Title: "Switch"})
							})
						})
					}, 160, 100)
					tt.SetScale(2)
					tt.Advance(time.Second)
					info, ok := tt.AccessByRole(ui.RoleSwitch, "Switch")
					if !ok {
						t.Fatal("switch not found")
					}
					r := info.Bounds
					img := tt.Image()
					scale := float32(img.Bounds().Dx()) / 160
					thumb := tokens.Foreground
					if on {
						thumb = tokens.PrimaryForeground
					}
					first, last := -1, -1
					for x := int(r.X * scale); x < int((r.X+r.W)*scale); x++ {
						pixel := img.RGBAAt(x, int((r.Y+r.H/2)*scale))
						if math.Abs(float64(int(pixel.R)-int(thumb.R))) < 5 {
							if first < 0 {
								first = x
							}
							last = x
						}
					}
					if first < 0 {
						t.Fatal("thumb not visible")
					}
					left := float32(first)/scale - r.X
					right := r.X + r.W - float32(last+1)/scale
					if left < 1.5 || right < 1.5 {
						t.Fatalf("thumb touches or crosses edge: left=%v right=%v track=%+v", left, right, r)
					}
					wantLeft := on == (direction == ui.RightToLeft)
					if (left < right) != wantLeft {
						t.Fatalf("thumb on wrong side: left=%v right=%v", left, right)
					}
				})
			}
		}
	}
}
