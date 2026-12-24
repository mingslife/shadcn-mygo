package buttongroup

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// twoOutline builds a horizontal group of two outline buttons and returns
// the tester with both bounds.
func twoOutline(t *testing.T, orientation Orientation) (*ui.Tester, ui.Rect, ui.Rect) {
	t.Helper()
	items := []Item{Button(true), Button(true)}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Group(Props{Orientation: orientation, Items: items, Title: "Actions"}, func() {
				StyleItem(btn.Button("First", btn.ButtonProps{Variant: btn.Outline}), 0, orientation, items)
				StyleItem(btn.Button("Second", btn.ButtonProps{Variant: btn.Outline}), 1, orientation, items)
			})
		})
	}, 320, 200)
	a, ok := tt.AccessByRole(ui.RoleButton, "First")
	if !ok {
		t.Fatalf("no First button; texts %q", tt.Texts())
	}
	b, ok := tt.AccessByRole(ui.RoleButton, "Second")
	if !ok {
		t.Fatalf("no Second button; texts %q", tt.Texts())
	}
	return tt, a.Bounds, b.Bounds
}

func TestHorizontalSeamSharesOneBorder(t *testing.T) {
	tt, a, b := twoOutline(t, Horizontal)
	if b.X != a.X+a.W {
		t.Fatalf("buttons not adjacent: %v then %v", a, b)
	}
	img := tt.Image()
	s := float32(img.Bounds().Dx()) / 320
	// The seam is the first button's right border (the second drops its
	// left one); sample it and the outer top border of the second button:
	// both must be the border color, with no gap or double line between.
	border := theme.Light().Border
	near := func(px color.RGBA) bool {
		d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -8 && v <= 8 }
		return d(px.R, border.R) && d(px.G, border.G) && d(px.B, border.B)
	}
	seam := img.RGBAAt(int((b.X-0.5)*s), int((b.Y+b.H/2)*s))
	outer := img.RGBAAt(int((b.X+b.W/2)*s), int(b.Y*s))
	if !near(seam) || !near(outer) {
		t.Errorf("seam %v / outer %v, want border %v on both", seam, outer, border)
	}
	inside := img.RGBAAt(int((b.X+2)*s), int((b.Y+b.H/2)*s))
	if near(inside) {
		t.Errorf("double border at seam: %v", inside)
	}
}

func TestVerticalStacksAdjacent(t *testing.T) {
	_, a, b := twoOutline(t, Vertical)
	if b.Y != a.Y+a.H {
		t.Errorf("buttons not stacked: %v then %v", a, b)
	}
	if a.X != b.X {
		t.Errorf("columns misaligned: %v vs %v", a.X, b.X)
	}
}

// In RTL the later (left) item drops its right border, so the seam is the
// first item's left border and the outer left edge of the last stays.
func TestHorizontalRTLSeamBorder(t *testing.T) {
	items := []Item{Button(true), Button(true)}
	tt := ui.NewTester(func() {
		theme.Apply()
		direction.Provider(direction.RightToLeft, func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				Group(Props{Items: items}, func() {
					StyleItem(btn.Button("First", btn.ButtonProps{Variant: btn.Outline}), 0, Horizontal, items)
					StyleItem(btn.Button("Second", btn.ButtonProps{Variant: btn.Outline}), 1, Horizontal, items)
				})
			})
		})
	}, 320, 200)
	first, _ := tt.AccessByRole(ui.RoleButton, "First")
	second, _ := tt.AccessByRole(ui.RoleButton, "Second")
	f, snd := first.Bounds, second.Bounds
	if snd.X+snd.W != f.X {
		t.Fatalf("buttons not adjacent in RTL: Second %v, First %v", snd, f)
	}
	img := tt.Image()
	s := float32(img.Bounds().Dx()) / 320
	border := theme.Light().Border
	near := func(px color.RGBA) bool {
		d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -8 && v <= 8 }
		return d(px.R, border.R) && d(px.G, border.G) && d(px.B, border.B)
	}
	seam := img.RGBAAt(int((f.X+0.5)*s), int((f.Y+f.H/2)*s))
	outer := img.RGBAAt(int((snd.X+0.5)*s), int((snd.Y+snd.H/2)*s))
	if !near(seam) || !near(outer) {
		t.Errorf("RTL seam %v / outer left %v, want border %v on both", seam, outer, border)
	}
	inside := img.RGBAAt(int((snd.X+snd.W-2)*s), int((snd.Y+snd.H/2)*s))
	if near(inside) {
		t.Errorf("double border at RTL seam: %v", inside)
	}
}

// In RTL the first item sits on the right: its outer right corners round
// and the outer left corners of the last round, with one shared border at
// the seam, as the physical radii flip.
func TestHorizontalRTLCornersAndSeam(t *testing.T) {
	items := []Item{Button(false), Button(false)}
	tt := ui.NewTester(func() {
		theme.Apply()
		direction.Provider(direction.RightToLeft, func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				Group(Props{Items: items}, func() {
					StyleItem(btn.Button("First", btn.ButtonProps{}), 0, Horizontal, items)
					StyleItem(btn.Button("Second", btn.ButtonProps{}), 1, Horizontal, items)
				})
			})
		})
	}, 320, 200)
	first, ok := tt.AccessByRole(ui.RoleButton, "First")
	if !ok {
		t.Fatalf("no First button; texts %q", tt.Texts())
	}
	second, ok := tt.AccessByRole(ui.RoleButton, "Second")
	if !ok {
		t.Fatalf("no Second button; texts %q", tt.Texts())
	}
	f, snd := first.Bounds, second.Bounds
	if f.X <= snd.X {
		t.Fatalf("RTL order wrong: First %v should be right of Second %v", f, snd)
	}
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / 320
	// 1.5 DIP inside the corner: inside a 10 radius arc it is still the
	// page, inside a square corner it would be the dark primary fill.
	corner := func(x, y float32) uint8 {
		return img.RGBAAt(int(x*scale), int(y*scale)).R
	}
	if r := corner(f.X+f.W-1.5, f.Y+1.5); r < 200 {
		t.Errorf("first button's outer top-right corner filled (R=%d), want rounded", r)
	}
	if r := corner(snd.X+1.5, snd.Y+1.5); r < 200 {
		t.Errorf("last button's outer top-left corner filled (R=%d), want rounded", r)
	}
	// Inner seam corners stay square.
	if r := corner(f.X+1.5, f.Y+1.5); r > 100 {
		t.Errorf("first button's inner top-left corner unfilled (R=%d), want square", r)
	}
	if r := corner(snd.X+snd.W-1.5, snd.Y+1.5); r > 100 {
		t.Errorf("last button's inner top-right corner unfilled (R=%d), want square", r)
	}
}

func TestGroupHasGroupRoleAndLabel(t *testing.T) {
	items := []Item{Button(false), Button(false)}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Group(Props{Items: items, Title: "Media controls"}, func() {
				StyleItem(btn.Button("One", btn.ButtonProps{}), 0, Horizontal, items)
				StyleItem(btn.Button("Two", btn.ButtonProps{}), 1, Horizontal, items)
			})
		})
	}, 320, 200)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Media controls"); !ok {
		t.Error("group not exposed with role group and its label")
	}
}

func TestTextPaintsMuted(t *testing.T) {
	items := []Item{{Kind: TextItem, Bordered: true}, Button(true)}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Group(Props{Items: items}, func() {
				StyleItem(Text("Label"), 0, Horizontal, items)
				StyleItem(btn.Button("Go", btn.ButtonProps{Variant: btn.Outline}), 1, Horizontal, items)
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleButton, "Go")
	if !ok {
		t.Fatalf("no Go button")
	}
	// The text box sits left of the button at the same height.
	img := tt.Image()
	s := float32(img.Bounds().Dx()) / 320
	b := info.Bounds
	px := img.RGBAAt(int((b.X-10)*s), int((b.Y+b.H/2)*s))
	got := style.RGB(px.R, px.G, px.B)
	want := theme.Light().Muted
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -2 && v <= 2 }
	if !d(got.R, want.R) || !d(got.G, want.G) || !d(got.B, want.B) {
		t.Errorf("text box fill = %+v, want Muted %+v", got, want)
	}
}
