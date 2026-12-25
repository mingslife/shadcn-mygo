package navigationmenu

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestChevronAnimatesWithOpenState(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			Menu([]Item{{Label: "Docs", Open: open, Panel: func() { Link(nil, "Introduction", "") }}})
		})
	}, 400, 300)
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Docs")
	if !ok {
		t.Fatal("trigger not found")
	}
	r := trigger.Bounds
	crop := image.Rect(int(r.X+r.W-25), int(r.Y+r.H/2-9), int(r.X+r.W-8), int(r.Y+r.H/2+9))
	different := func(a, b *image.RGBA) bool {
		for y := crop.Min.Y; y < crop.Max.Y; y++ {
			for x := crop.Min.X; x < crop.Max.X; x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					return true
				}
			}
		}
		return false
	}
	closed := tt.Image()
	open.Set(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	middle := tt.Image()
	tt.Advance(400 * time.Millisecond)
	opened := tt.Image()
	if !different(closed, middle) || !different(middle, opened) {
		t.Fatal("chevron did not animate through intermediate and open positions")
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if different(closed, tt.Image()) {
		t.Fatal("chevron did not return to its closed position")
	}
}
