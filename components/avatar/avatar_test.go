package avatar

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Sizes are 24, 32, 40 and 48, as the docs' sm, default, lg and xl.
func TestSizes(t *testing.T) {
	var a [4]ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Row().Style(s.Gap(8)).Children(func() {
			a[0] = Avatar(Props{Size: Small, Fallback: "CN"})
			a[1] = Avatar(Props{Fallback: "CN"})
			a[2] = Avatar(Props{Size: Large, Fallback: "CN"})
			a[3] = Avatar(Props{Size: ExtraLarge, Fallback: "CN"})
		})
	}, 300, 100)
	tt.Frame()
	for i, want := range []float32{24, 32, 40, 48} {
		r := a[i].LayoutBounds()
		if r.W != want || r.H != want {
			t.Errorf("size %d: got %v×%v, want %v", i, r.W, r.H, want)
		}
	}
}

// Grouped members sit 24 apart, as -space-x-2 on 32 wide avatars; the count
// ends the row. In RTL the row reverses.
func TestGroupSpacing(t *testing.T) {
	var g, a1, a2 ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
			g = Group(func() {
				a1 = Avatar(Props{Fallback: "CN", Ring: true})
				a2 = Avatar(Props{Fallback: "ER", Ring: true})
				GroupCount(CountProps{Text: "+3"})
			})
		})
	}, 300, 64)
	tt.Frame()
	if r1, r2 := a1.LayoutBounds(), a2.LayoutBounds(); r2.X-r1.X != 24 {
		t.Errorf("members %v apart, want 24", r2.X-r1.X)
	}
	if r := g.LayoutBounds(); r.W != 84 {
		t.Errorf("group width %v, want 84 (36+24+24)", r.W)
	}

	var rtl1, rtl2 ui.Element
	ui.NewTester(func() {
		theme.Apply()
		direction.Provider(direction.RightToLeft, func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				Group(func() {
					rtl1 = Avatar(Props{Fallback: "CN", Ring: true})
					rtl2 = Avatar(Props{Fallback: "ER", Ring: true})
				})
			})
		})
	}, 300, 64).Frame()
	if r1, r2 := rtl1.LayoutBounds(), rtl2.LayoutBounds(); r1.X-r2.X != 24 {
		t.Errorf("RTL members %v apart, want 24", r1.X-r2.X)
	}
}
